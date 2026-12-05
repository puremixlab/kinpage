package remoteworkspace

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"windows/internal/attachments"
	"windows/internal/localapi"
	"windows/internal/publisher"
	"windows/internal/store"
)

func TestPairedMobileClientRecoversSharedPublication(t *testing.T) {
	mobileDir := os.Getenv("KINPAGE_MOBILE_CLIENT_DIR")
	if mobileDir == "" {
		t.Skip("set KINPAGE_MOBILE_CLIENT_DIR to the companion mobile checkout")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	dir := t.TempDir()
	root := filepath.Join(dir, "desktop")
	library, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := library.CreateSite("Field Notes", "")
	if err != nil {
		t.Fatal(err)
	}
	broker := NewRelay()
	var droppedPair, droppedTask atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dropPair := r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/pair") && droppedPair.CompareAndSwap(false, true)
		dropTask := r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/mobile/publish-tasks") && droppedTask.CompareAndSwap(false, true)
		if dropPair || dropTask {
			committed := httptest.NewRecorder()
			broker.ServeHTTP(committed, r)
			if (dropPair && committed.Code != http.StatusCreated) || (dropTask && committed.Code != http.StatusAccepted) {
				t.Errorf("expected a committed operation before dropping its receipt, got %d", committed.Code)
			}
			panic(http.ErrAbortHandler)
		}
		broker.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	t.Cleanup(broker.Close)
	openDesktop := func(lib *store.Store) (*Host, string, func()) {
		t.Helper()
		open := func() (*store.Store, error) { return lib, nil }
		api := localapi.NewServer(localapi.Backend{OpenStore: open, WakePublications: func() {}})
		return runTestHost(t, server, broker, root, "Windows for test", func() (string, error) {
			id, _, err := lib.PublishWorkspace()
			return id, err
		}, http.HandlerFunc(api.ServePairedMobile))
	}
	host, hostID, stopDesktop := openDesktop(library)
	link, _ := newTestPairing(t, host)
	token, err := newKey()
	if err != nil {
		t.Fatal(err)
	}
	photo := image.NewRGBA(image.Rect(0, 0, 24, 16))
	photo.Set(8, 8, color.RGBA{R: 104, G: 192, B: 216, A: 255})
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, photo, nil); err != nil {
		t.Fatal(err)
	}
	pairing, _ := json.Marshal(map[string]string{
		"link": link.String(), "token": token, "jpeg": base64.StdEncoding.EncodeToString(jpegBytes.Bytes()),
	})
	pairingFile := filepath.Join(dir, "pairing.json")
	cert := filepath.Join(dir, "relay-ca.pem")
	if err := os.WriteFile(pairingFile, pairing, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	runClient := func(phase, taskID, desktopTaskID string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "node", filepath.Join("..", "..", "testdata", "mobile-publish-client.mjs"),
			phase, mobileDir, server.URL, filepath.Join(dir, "mobile.db"), site.ID, taskID, desktopTaskID, pairingFile)
		cmd.Env = append(os.Environ(), "NODE_EXTRA_CA_CERTS="+cert)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("paired mobile client %s: %v\n%s", phase, err, output)
		}
	}
	runClient("drop", "", "")
	jobs := library.PublishJobs()
	if len(jobs) != 1 || jobs[0].Task.Status != store.PublishAccepted || len(host.Status().Devices) != 1 {
		t.Fatal("expected one persisted pairing and one accepted publish task")
	}
	taskID := jobs[0].Task.TaskID
	stopDesktop()
	waitUntil(t, func() bool {
		broker.mu.Lock()
		defer broker.mu.Unlock()
		return broker.desktops[hostID] == nil
	})
	runClient("offline", "", "")
	library, err = store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	host, restartedID, _ := openDesktop(library)
	if hostID != restartedID {
		t.Fatal("desktop relay ID changed on restart")
	}
	setStatus := func(id string, status store.PublishStatus) {
		t.Helper()
		job, ok := library.PublishJob(id)
		if !ok {
			t.Fatal("missing publish job", id)
		}
		job.Task.Status = status
		if err := library.UpdatePublishJob(&job); err != nil {
			t.Fatal(err)
		}
	}
	setStatus(taskID, store.PublishPublishing)
	runClient("replay", taskID, "")
	articles, err := library.ListArticles(site.ID)
	if err != nil || len(articles) != 1 || len(library.PublishJobs()) != 1 {
		t.Fatalf("after relay receipt loss and restart: %d articles, %d tasks, %v", len(articles), len(library.PublishJobs()), err)
	}
	imageName := store.MobileImageName(jpegBytes.Bytes())
	if len(articles[0].Attachments) != 1 || articles[0].Attachments[0] != imageName {
		t.Fatal("confirmed image missing from the saved article")
	}
	stage := filepath.Join(dir, "site")
	if err := publisher.StagePublicSite(stage, site, articles, "", root); err != nil {
		t.Fatal(err)
	}
	if !attachments.MatchesMobileImage(filepath.Join(stage, articles[0].ID, imageName), imageName) {
		t.Fatal("confirmed JPEG missing from the site snapshot")
	}
	page, err := os.ReadFile(filepath.Join(stage, articles[0].ID, "index.html"))
	if err != nil || !bytes.Contains(page, []byte(`src="`+imageName+`"`)) {
		t.Fatal("published HTML does not use the staged attachment", err)
	}
	t.Logf("After lost receipts and reopening both stores: 1 article, 1 task (%s)", taskID)
	desktopTask, err := library.AcceptDesktopPublication(site.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	setStatus(taskID, store.PublishCompleted)
	setStatus(desktopTask.TaskID, store.PublishCompleted)
	runClient("complete", taskID, desktopTask.TaskID)
	if err := host.Revoke(deviceID(server.URL, token)); err != nil {
		t.Fatal(err)
	}
	runClient("revoked", "", "")
}
