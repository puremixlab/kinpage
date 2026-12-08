package publisher

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"windows/internal/attachments"
	"windows/internal/buildcache"
	"windows/internal/store"
)

type fakeNode struct {
	added       bool
	published   bool
	failPublish bool
}

func TestCachedPublicationMatchesFreshBuildAfterEditAndRemoval(t *testing.T) {
	root := t.TempDir()
	cache := buildcache.Open(filepath.Join(root, "cache"), "test")
	storeDB, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := storeDB.CreateSite("Site", "")
	if err != nil {
		t.Fatal(err)
	}
	keep, err := storeDB.SaveArticle(site.ID, "", "Keep", "**Same body**")
	if err != nil {
		t.Fatal(err)
	}
	change, err := storeDB.SaveArticle(site.ID, "", "Change", "Old body")
	if err != nil {
		t.Fatal(err)
	}
	remove, err := storeDB.SaveArticle(site.ID, "", "Remove", "Old post")
	if err != nil {
		t.Fatal(err)
	}
	attachment := filepath.Join(t.TempDir(), "photo.png")
	if err := os.WriteFile(attachment, []byte("registered attachment"), 0600); err != nil {
		t.Fatal(err)
	}
	keep, err = attachments.Add(root, storeDB, site.ID, keep.ID, attachment)
	if err != nil {
		t.Fatal(err)
	}
	keep, err = storeDB.UpdateArticleSettings(site.ID, keep.ID, "keep", 0, "", false, 0)
	if err != nil {
		t.Fatal(err)
	}
	before, after := t.TempDir(), t.TempDir()
	if err := StagePublicSiteCached(before, site, []store.Article{keep, change, remove}, "", root, cache); err != nil {
		t.Fatal(err)
	}
	change.Title, change.Content = "Changed", "New body"
	if err := StagePublicSiteCached(after, site, []store.Article{keep, change}, "", root, cache); err != nil {
		t.Fatal(err)
	}
	fresh := t.TempDir()
	if err := StagePublicSite(fresh, site, []store.Article{keep, change}, "", root); err != nil {
		t.Fatal(err)
	}
	snapshot := func(dir string) map[string]string {
		t.Helper()
		files := make(map[string]string)
		if err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			name, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			files[name] = string(data)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return files
	}
	if !reflect.DeepEqual(snapshot(after), snapshot(fresh)) {
		t.Fatal("cached build did not match a fresh publication")
	}
	oldFile, err := os.Stat(filepath.Join(before, keep.ID, "photo.png"))
	if err != nil {
		t.Fatal(err)
	}
	newFile, err := os.Stat(filepath.Join(after, "keep", "photo.png"))
	if err != nil || !os.SameFile(oldFile, newFile) {
		t.Fatalf("cached attachment was not reused by the alias: %v", err)
	}
}

func TestStagedPodcastIncludesActualAudioAndEnclosureSize(t *testing.T) {
	root := t.TempDir()
	library, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := library.CreateSite("Podcast", "")
	if err != nil {
		t.Fatal(err)
	}
	post, err := library.SaveArticle(site.ID, "", "Episode", "Body")
	if err != nil {
		t.Fatal(err)
	}
	wav := make([]byte, 44+16000)
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 1)
	binary.LittleEndian.PutUint32(wav[24:], 8000)
	binary.LittleEndian.PutUint32(wav[28:], 16000)
	binary.LittleEndian.PutUint16(wav[32:], 2)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], 16000)
	file := filepath.Join(t.TempDir(), "episode.wav")
	if err = os.WriteFile(file, wav, 0600); err != nil {
		t.Fatal(err)
	}
	post, err = attachments.Add(root, library, site.ID, post.ID, file)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err = StagePublicSite(dir, site, []store.Article{post}, "", root); err != nil {
		t.Fatal(err)
	}
	feed, err := os.ReadFile(filepath.Join(dir, "podcast.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(feed), `length="16044"`) || !strings.Contains(string(feed), "episode.wav") {
		t.Fatalf("missing audio details: %s", feed)
	}
	actual, err := os.ReadFile(filepath.Join(dir, post.ID, "episode.wav"))
	if err != nil || len(actual) != len(wav) {
		t.Fatalf("missing staged audio: %v", err)
	}
}

type attachmentNode struct {
	fakeNode
	expected string
}

func (n *attachmentNode) Add(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, n.expected, "photo.png"))
	if err != nil || string(b) != "image bytes" {
		return "", errors.New("attachment absent")
	}
	return n.fakeNode.Add(dir)
}
func (n *attachmentNode) PublishOnline(key, cid string) (string, error) { return "test-name", nil }
func TestPublishIncludesWindowsAttachment(t *testing.T) {
	root := t.TempDir()
	library, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := library.CreateSite("Site", "")
	if err != nil {
		t.Fatal(err)
	}
	post, err := library.SaveArticle(site.ID, "", "Title", "Body")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "photo.png")
	if err = os.WriteFile(file, []byte("image bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	post, err = attachments.Add(root, library, site.ID, post.ID, file)
	if err != nil {
		t.Fatal(err)
	}
	node := &attachmentNode{expected: post.ID}
	_, err = PublishWithAssets(node, t.TempDir(), site, []store.Article{post}, "", root)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPublishCopiesAttachmentsToCustomPath(t *testing.T) {
	root := t.TempDir()
	library, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := library.CreateSite("Site", "")
	if err != nil {
		t.Fatal(err)
	}
	post, err := library.SaveArticle(site.ID, "", "Title", "Body")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "photo.png")
	if err = os.WriteFile(file, []byte("image bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	post, err = attachments.Add(root, library, site.ID, post.ID, file)
	if err != nil {
		t.Fatal(err)
	}
	post, err = library.UpdateArticleSettings(site.ID, post.ID, "custom-path", 0, "", false, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = PublishWithAssets(&attachmentNode{expected: "custom-path"}, t.TempDir(), site, []store.Article{post}, "", root); err != nil {
		t.Fatal(err)
	}
}

func (n *fakeNode) LookupKey(name string) (string, error) { return "test-name", nil }

func (n *fakeNode) EnsureKey(name string) (string, error) { return "test-name", nil }
func (n *fakeNode) Add(dir string) (string, error) {
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		return "", err
	}
	n.added = true
	return "test-cid", nil
}
func (n *fakeNode) PublishOnline(key, cid string) (string, error) {
	if n.failPublish {
		return "", errors.New("network unavailable")
	}
	if key != "SITE-1" || cid != "test-cid" {
		return "", errors.New("wrong key or CID")
	}
	n.published = true
	return "test-name", nil
}

func TestPublishBuildsSiteAndReportsNetworkResult(t *testing.T) {
	node := &fakeNode{}
	result, err := Publish(node, t.TempDir(), store.Site{ID: "SITE-1", Name: "Test"}, []store.Article{{ID: "POST-1", SiteID: "SITE-1", Title: "Hi"}})
	if err != nil {
		t.Fatal(err)
	}
	if !node.added || !node.published || result.CID != "test-cid" || result.IPNS != "test-name" {
		t.Fatalf("result = %#v", result)
	}
}

func TestPublishDoesNotReportSuccessOnNetworkFailure(t *testing.T) {
	node := &fakeNode{failPublish: true}
	result, err := Publish(node, t.TempDir(), store.Site{ID: "SITE-1", Name: "Test"}, nil)
	if err == nil || result.IPNS != "" {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
}

func TestPublishRejectsWrongExistingIdentity(t *testing.T) {
	node := &fakeNode{}
	_, err := Publish(node, t.TempDir(), store.Site{ID: "SITE-1", Name: "Test", IPNS: "other-name"}, nil)
	if err == nil || node.added || node.published {
		t.Fatalf("err=%v, node=%#v", err, node)
	}
}

func TestPublishDirectoryChecksIdentityBeforeAdding(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("published page"), 0600); err != nil {
		t.Fatal(err)
	}
	node := &fakeNode{}
	_, err := PublishDirectory(node, dir, store.Site{ID: "SITE-1", IPNS: "other-name"})
	if err == nil || node.added || node.published {
		t.Fatalf("identity mismatch published: %v %#v", err, node)
	}
	result, err := PublishDirectory(node, dir, store.Site{ID: "SITE-1", IPNS: "test-name"})
	if err != nil || !node.added || !node.published || result.CID != "test-cid" {
		t.Fatalf("result=%#v err=%v node=%#v", result, err, node)
	}
}
