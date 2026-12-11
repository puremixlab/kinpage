package nativeui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"windows/internal/publicgateway"
	"windows/internal/publisher"
	"windows/internal/store"
)

func TestPublicGatewayURLGenerationAndNormalization(t *testing.T) {
	if got := publicgateway.Normalize(""); got != publicgateway.Ethna {
		t.Fatalf("empty gateway = %q, want %q", got, publicgateway.Ethna)
	}
	if got := publicgateway.Normalize("unknown"); got != publicgateway.Ethna {
		t.Fatalf("unknown gateway = %q, want %q", got, publicgateway.Ethna)
	}
	if got := publicgateway.Normalize(" Aleph \t"); got != publicgateway.Aleph {
		t.Fatalf("aleph gateway = %q, want %q", got, publicgateway.Aleph)
	}
	if got := publicgateway.Normalize("ethna.me"); got != publicgateway.Ethna {
		t.Fatalf("ethna.me gateway = %q, want %q", got, publicgateway.Ethna)
	}

	site := store.Site{
		ID:               "s1",
		Name:             "Test",
		IPNS:             "k51qzi5uqu5dg8w1234567890abcdef",
		LastPublishedCID: "bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi",
	}
	if got := publicgateway.SiteURL(publicgateway.EthSucks, site); got != "https://k51qzi5uqu5dg8w1234567890abcdef.eth.sucks/" {
		t.Fatalf("eth.sucks IPNS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.Ethna, site); got != "https://ethna.me/ipns/k51qzi5uqu5dg8w1234567890abcdef/" {
		t.Fatalf("ethna.me IPNS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.Ethna, store.Site{LastPublishedCID: site.LastPublishedCID}); got != "https://ethna.me/ipfs/bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi/" {
		t.Fatalf("ethna.me CID URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.Aleph, site); got != "https://ipfs.aleph.cloud/ipns/k51qzi5uqu5dg8w1234567890abcdef/" {
		t.Fatalf("aleph IPNS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.EthLimo, site); got != "https://ethna.me/ipns/k51qzi5uqu5dg8w1234567890abcdef/" {
		t.Fatalf("eth.limo IPNS fallback URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.EthLimo, store.Site{LastPublishedCID: site.LastPublishedCID}); got != "https://ethna.me/ipfs/"+site.LastPublishedCID+"/" {
		t.Fatalf("eth.limo CID fallback URL = %q", got)
	}

	ensSite := store.Site{Domain: "planetable.eth"}
	if got := publicgateway.SiteURL(publicgateway.EthSucks, ensSite); got != "https://planetable.eth.sucks/" {
		t.Fatalf("eth.sucks ENS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.Ethna, ensSite); got != "https://planetable.ethna.me/" {
		t.Fatalf("ethna.me ENS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.EthLimo, ensSite); got != "https://planetable.eth.limo/" {
		t.Fatalf("eth.limo ENS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.EthLimo, store.Site{Domain: "docs.ens.eth"}); got != "https://docs.ens.eth.limo/" {
		t.Fatalf("eth.limo multi-label ENS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.Ethna, store.Site{Domain: "sub.planetable.eth"}); got != "https://ethna.me/ipns/sub.planetable.eth/" {
		t.Fatalf("ethna.me multi-label ENS URL = %q", got)
	}
	if got := publicgateway.SiteURL(publicgateway.Aleph, ensSite); got != "https://ipfs.aleph.cloud/ipns/planetable.eth/" {
		t.Fatalf("aleph ENS URL = %q", got)
	}

	customSite := store.Site{Domain: "blog.example.com", IPNS: site.IPNS}
	if got := publicgateway.SiteURL(publicgateway.EthSucks, customSite); got != "https://blog.example.com/" {
		t.Fatalf("custom domain URL = %q", got)
	}

	if got := siteLocalGatewayURL("http://127.0.0.1:8080/", site); got != "http://127.0.0.1:8080/ipns/k51qzi5uqu5dg8w1234567890abcdef/" {
		t.Fatalf("local gateway URL = %q", got)
	}
}

func TestPublicGatewayRestoresRemovedSelectionsAsDefault(t *testing.T) {
	for _, gateway := range []string{"dweb.link", "ipfs.io"} {
		t.Run(gateway, func(t *testing.T) {
			prefsFile := filepath.Join(t.TempDir(), "nativeui-layout.json")
			if err := os.WriteFile(prefsFile, []byte(`{"publicGateway":"`+gateway+`"}`), 0o600); err != nil {
				t.Fatal(err)
			}
			app := New(&fakeBackend{})
			app.EnablePrefsPersistence(prefsFile)
			if got := app.PublicGateway(); got != publicgateway.Ethna {
				t.Fatalf("restored gateway = %q, want %q", got, publicgateway.Ethna)
			}
		})
	}
}

func TestPublicGatewayPersistsAndRendersInSettingsAndPublishModal(t *testing.T) {
	prefsFile := filepath.Join(t.TempDir(), "nativeui-layout.json")
	site := store.Site{
		ID:               "s1",
		Name:             "山野通信",
		Domain:           "planetable.eth",
		IPNS:             "k51qzi5uqu5dg8w1234567890abcdef",
		LastPublishedCID: "bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi",
	}
	backend := &fakeBackend{sites: []store.Site{site}}

	app := New(backend)
	app.EnablePrefsPersistence(prefsFile)
	app.SetPublicGateway(publicgateway.EthLimo)

	// Reload in a fresh App instance to verify persistence.
	reloaded := New(backend)
	reloaded.EnablePrefsPersistence(prefsFile)
	if got := reloaded.PublicGateway(); got != publicgateway.EthLimo {
		t.Fatalf("persisted PublicGateway = %q, want %q", got, publicgateway.EthLimo)
	}

	var copied, opened string
	reloaded.copyClipboard = func(s string) { copied = s }
	reloaded.openExternal = func(u string) error { opened = u; return nil }
	reloaded.ipfsModal.status.Gateway = "http://127.0.0.1:8080"

	tt := ui.NewTester(reloaded.View, 1280, 820)

	// 1. Verify Global Settings -> General displays the Public Gateway selector.
	reloaded.openToolsModal(toolsTabGeneral)
	tt.Frame()
	for _, label := range []string{"ethna.me", "eth.limo", "eth.sucks", "Aleph Cloud"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing gateway option %q in Global Settings -> General", label)
		}
	}
	for _, label := range []string{"dweb.link", "ipfs.io"} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("removed gateway %q still shown in Global Settings -> General", label)
		}
	}
	reloaded.toolsModal.open = false

	// 2. Verify Site Settings -> Publish Behavior displays the persisted site URLs.
	reloaded.openSiteSettings(site)
	reloaded.siteSettings.tab = siteSettingsTabPublish
	tt.Frame()
	wantLimoURL := "https://planetable.eth.limo/"
	if _, ok := tt.Find(wantLimoURL); !ok {
		t.Fatalf("expected site public URL %q in Site Settings -> Publish Behavior", wantLimoURL)
	}
	reloaded.siteSettings.open = false

	// 3. Verify Publish Details modal shows the computed public URL and supports copy/open.
	reloaded.publishModal = publishModalState{
		open:     true,
		siteName: site.Name,
		result:   publisher.Result{CID: site.LastPublishedCID, IPNS: site.IPNS, Revision: 3},
	}
	tt.Frame()
	if _, ok := tt.Find(wantLimoURL); !ok {
		t.Fatalf("expected publish modal to show public URL %q", wantLimoURL)
	}

	// Exercise copy & open helpers directly.
	reloaded.copyToClipboard(nil, wantLimoURL, "copied")
	reloaded.openSiteURL(nil, wantLimoURL)
	if copied != wantLimoURL || opened != wantLimoURL {
		t.Fatalf("copy/open hooks mismatch: copied=%q opened=%q", copied, opened)
	}

	// Verify Global & Site Settings search find the new gateway and address entries.
	if matches := reloaded.matchSettingsSearch("网关", reloaded.globalSettingsSearchItems()); len(matches) == 0 || !strings.Contains(matches[0].targetID, "gateway") {
		t.Fatalf("expected global settings search for 网关 to match global-gateway, got %+v", matches)
	}
	if matches := reloaded.matchSettingsSearch("地址", siteSettingsSearchItems()); len(matches) == 0 {
		t.Fatalf("expected site settings search for 地址 to match site-publish-address")
	}
}

func TestArticleToolbarOpenRemoteAndLocal(t *testing.T) {
	site := store.Site{
		ID:               "s1",
		Name:             "山野通信",
		IPNS:             "k51qzi5uqu5dg8w1234567890abcdef",
		LastPublishedCID: "bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi",
	}
	artWithSlug := store.Article{ID: "art-1", SiteID: "s1", Title: "秋日笔记", Slug: "autumn-note", Content: "正文"}
	artNoSlug := store.Article{ID: "art-2", SiteID: "s1", Title: "无别名文章", Content: "正文"}

	ethSucksBase := publicgateway.SiteURL(publicgateway.EthSucks, site)
	if got := publicgateway.ArticleURL(ethSucksBase, artWithSlug); got != "https://k51qzi5uqu5dg8w1234567890abcdef.eth.sucks/autumn-note/" {
		t.Fatalf("articlePublicURL(slug) = %q", got)
	}
	alephBase := publicgateway.SiteURL(publicgateway.Aleph, site)
	if got := publicgateway.ArticleURL(alephBase, artNoSlug); got != "https://ipfs.aleph.cloud/ipns/k51qzi5uqu5dg8w1234567890abcdef/art-2/" {
		t.Fatalf("articlePublicURL(id) = %q", got)
	}
	if got := articleLocalGatewayURL("http://127.0.0.1:8080", site, artWithSlug); got != "http://127.0.0.1:8080/ipns/k51qzi5uqu5dg8w1234567890abcdef/autumn-note/" {
		t.Fatalf("articleLocalGatewayURL(slug) = %q", got)
	}

	backend := &fakeBackend{
		sites:    []store.Site{site},
		articles: []store.Article{artWithSlug},
	}
	app := New(backend)
	app.ipfsModal.status.Gateway = "http://127.0.0.1:8080"
	app.openArticleForRead("s1", "art-1")

	var opened []string
	app.openExternal = func(u string) error {
		opened = append(opened, u)
		return nil
	}

	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()

	if err := tt.Click(app.t("toolbar.openRemote")); err != nil {
		t.Fatalf("click remote open toolbar button %q: %v", app.t("toolbar.openRemote"), err)
	}
	tt.Frame()

	if err := tt.Click(app.t("toolbar.openLocal")); err != nil {
		t.Fatalf("click local open toolbar button %q: %v", app.t("toolbar.openLocal"), err)
	}
	tt.Frame()

	if len(opened) != 2 {
		t.Fatalf("expected 2 opened URLs (remote + local), got %v", opened)
	}
	if opened[0] != "https://ethna.me/ipns/k51qzi5uqu5dg8w1234567890abcdef/autumn-note/" {
		t.Fatalf("remote opened = %q", opened[0])
	}
	if opened[1] != "http://127.0.0.1:8080/ipns/k51qzi5uqu5dg8w1234567890abcdef/autumn-note/" {
		t.Fatalf("local opened = %q", opened[1])
	}
}
