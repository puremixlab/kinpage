package nativeui

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func TestENSNameNormalizationAndIPNSDisplay(t *testing.T) {
	if !validENSName("Alice.ETH") || normalizeENSName("https://Alice.ETH/") != "alice.eth" {
		t.Fatal("expected valid normalized ENS name for Alice.ETH")
	}
	if !validENSName("blog.alice.eth") {
		t.Fatal("expected subdomain ENS name to be valid")
	}
	for _, bad := range []string{"", ".eth", "alice.com", "bad name.eth", "alice.eth/post"} {
		if validENSName(bad) {
			t.Fatalf("expected %q to be rejected as invalid ENS name", bad)
		}
	}

	const ipns = "k51qzi5uqu5dg8w1234567890abcdef"
	if got := formatIPNSDisplay(ipns, ""); got != ipns {
		t.Fatalf("formatIPNSDisplay without ENS = %q, want %q", got, ipns)
	}
	if got := formatIPNSDisplay(ipns, "Alice.ETH"); got != ipns+" · alice.eth" {
		t.Fatalf("formatIPNSDisplay with ENS = %q, want %q", got, ipns+" · alice.eth")
	}
	if got := formatIPNSDisplay("", "alice.eth"); got != "ipns://alice.eth" {
		t.Fatalf("formatIPNSDisplay with ENS only = %q, want %q", got, "ipns://alice.eth")
	}
}

func TestSiteSettingsPublishTabBindAndUnbindENS(t *testing.T) {
	now := time.Now()
	const ipns = "k51qzi5uqu5dg8w1234567890abcdef"
	backend := &fakeBackend{
		sites: []store.Site{{
			ID:              "s1",
			Name:            "山野通信",
			IPNS:            ipns,
			TwitterUsername: "kinpage",
			GithubUsername:  "puremixlab",
			Created:         now,
		}},
	}
	app := New(backend)
	var copied string
	app.copyClipboard = func(s string) { copied = s }
	app.openSiteSettings(backend.sites[0])
	app.siteSettings.tab = siteSettingsTabPublish

	// Reject invalid non-.eth domain.
	app.siteSettings.ensName = "example.com"
	app.saveSiteSettings()
	if app.siteSettings.err == "" {
		t.Fatal("expected validation error for non-.eth ENS name")
	}
	if backend.sites[0].Domain != "" {
		t.Fatalf("invalid ENS should not persist, got domain=%q", backend.sites[0].Domain)
	}

	// Bind valid ENS name: persists normalized Domain and preserves social fields.
	app.siteSettings.ensName = "Alice.ETH"
	app.saveSiteSettings()
	if app.siteSettings.err != "" {
		t.Fatalf("unexpected error saving valid ENS: %s", app.siteSettings.err)
	}
	if backend.sites[0].Domain != "alice.eth" {
		t.Fatalf("expected persisted domain alice.eth, got %q", backend.sites[0].Domain)
	}
	if backend.sites[0].TwitterUsername != "kinpage" || backend.sites[0].GithubUsername != "puremixlab" {
		t.Fatalf("saving ENS overwrote social profile: %+v", backend.sites[0])
	}

	// Render Publish Behavior tab: IPNS row shows IPNS suffixed with .eth name, copy hash works.
	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()
	if _, ok := tt.Find(ipns + " · alice.eth"); !ok {
		t.Fatalf("expected Publish Behavior tab to render IPNS with .eth suffix %q", ipns+" · alice.eth")
	}
	if err := tt.Click(app.t("siteSettings.ensCopyContentHash")); err != nil {
		t.Fatalf("click copy Content Hash button: %v", err)
	}
	tt.Frame()
	if copied != "ipns://"+ipns {
		t.Fatalf("copied Content Hash = %q, want %q", copied, "ipns://"+ipns)
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "site-settings-publish-ens.png", tt)
	}

	// Unbind ENS clears .eth domain while keeping social profile intact.
	app.siteSettings.ensName = ""
	app.saveSiteSettings()
	if app.siteSettings.err != "" || backend.sites[0].Domain != "" {
		t.Fatalf("expected ENS unbound cleanly, err=%q domain=%q", app.siteSettings.err, backend.sites[0].Domain)
	}
	if backend.sites[0].TwitterUsername != "kinpage" {
		t.Fatalf("unbinding ENS should preserve social links, got %+v", backend.sites[0])
	}

	// Saving Publish Behavior without ENS must not clear an existing non-.eth custom domain.
	backend.sites[0].Domain = "blog.example.com"
	app.Reload()
	app.openSiteSettings(backend.sites[0])
	app.siteSettings.tab = siteSettingsTabPublish
	app.saveSiteSettings()
	if backend.sites[0].Domain != "blog.example.com" {
		t.Fatalf("saving publish tab with empty ENS should preserve non-.eth domain, got %q", backend.sites[0].Domain)
	}
}
