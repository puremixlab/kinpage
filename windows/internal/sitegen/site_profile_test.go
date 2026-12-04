package sitegen

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"windows/internal/store"
)

func TestSiteProfileAppearsInRSSAndPublicMetadata(t *testing.T) {
	dir := t.TempDir()
	site := store.Site{ID: "S", Name: "Site", Domain: "example.eth", GithubUsername: "alice-smith", TwitterUsername: "alice", DiscordLink: "https://discord.gg/xyz"}
	article := store.Article{ID: "POST", SiteID: "S", Title: "Post", Created: time.Now()}
	if err := Render(dir, site, []store.Article{article}); err != nil {
		t.Fatal(err)
	}
	rss, err := os.ReadFile(filepath.Join(dir, "rss.xml"))
	if err != nil || !strings.Contains(string(rss), "https://example.eth.limo/POST/") {
		t.Fatalf("wrong RSS base: %s %v", rss, err)
	}
	meta, err := os.ReadFile(filepath.Join(dir, "planet.json"))
	if err != nil || !strings.Contains(string(meta), `"githubUsername": "alice-smith"`) {
		t.Fatalf("profile missing: %s %v", meta, err)
	}
	index, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil || !strings.Contains(string(index), "https://github.com/alice-smith") {
		t.Fatalf("social link missing: %s %v", index, err)
	}
}

func TestVerifiedTemplatesRenderSocialLinksAsWorkingHTMLURLs(t *testing.T) {
	root := os.Getenv("PLANET_TEST_TEMPLATES_DIR")
	if root == "" {
		t.Skip("verified templates unavailable")
	}
	for _, name := range []string{"plain", "gamedb", "grid", "sepia"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			site := store.Site{ID: "S", Name: "Site", GithubUsername: "alice-smith", DiscordLink: "https://discord.gg/hello-world"}
			if err := RenderWithTemplate(dir, site, nil, filepath.Join(root, name)); err != nil {
				t.Fatal(err)
			}
			page, err := os.ReadFile(filepath.Join(dir, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(page), `href="https://github.com/alice-smith"`) {
				t.Fatalf("broken GitHub link in %s", name)
			}
			if name != "gamedb" && name != "grid" && !strings.Contains(string(page), `href="https://discord.gg/hello-world"`) {
				t.Fatalf("broken Discord link in %s", name)
			}
		})
	}
}

func TestVerifiedTemplatesExposeAllConfiguredSocialLinks(t *testing.T) {
	root := os.Getenv("PLANET_TEST_TEMPLATES_DIR")
	if root == "" {
		t.Skip("verified templates unavailable")
	}
	for _, name := range []string{"plain", "gamedb", "grid", "platinum", "sepia"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			site := store.Site{ID: "S", Name: "Site", GithubUsername: "alice", MastodonUsername: "@alice@social.example", DiscordLink: "https://discord.gg/xyz"}
			if err := RenderWithTemplate(dir, site, nil, filepath.Join(root, name)); err != nil {
				t.Fatal(err)
			}
			page, err := os.ReadFile(filepath.Join(dir, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			for _, link := range []string{"https://github.com/alice", "https://social.example/@alice", "https://discord.gg/xyz"} {
				if !strings.Contains(string(page), `href="`+link+`"`) {
					t.Errorf("missing %s in %s", link, name)
				}
			}
		})
	}
}

func TestCustomDomainAppliesToTemplateSocialImage(t *testing.T) {
	root := os.Getenv("PLANET_TEST_TEMPLATES_DIR")
	if root == "" {
		t.Skip("verified templates unavailable")
	}
	dir := t.TempDir()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	site := store.Site{ID: "S", Name: "Site", Domain: "site.example.com", IPNS: "k51test", AvatarPNG: base64.StdEncoding.EncodeToString(encoded.Bytes())}
	if err := RenderWithTemplate(dir, site, nil, filepath.Join(root, "sepia")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil || !strings.Contains(string(b), "https://site.example.com/avatar.png") {
		t.Fatalf("wrong social image: %v", err)
	}
}

func TestBuiltinTemplatesRenderSocialLinksWithoutFallbackOnArticles(t *testing.T) {
	builtinsRoot := filepath.Join("..", "templateinstall", "builtins")
	templateDirs := []struct {
		name string
		rel  string
	}{
		{name: "plain", rel: "plain"},
		{name: "grid", rel: "grid"},
		{name: "platinum", rel: "platinum"},
		{name: "sepia", rel: "sepia"},
		{name: "gamedb", rel: "gamedb"},
	}
	wantLinks := []string{
		`href="https://twitter.com/alice"`,
		`href="https://github.com/alice-smith"`,
		`href="https://t.me/alice_tg"`,
		`href="https://social.example/@alice"`,
		`href="https://discord.gg/xyz"`,
	}

	for _, tc := range templateDirs {
		t.Run(tc.name+"_bound", func(t *testing.T) {
			dir := t.TempDir()
			site := store.Site{
				ID:               "S",
				Name:             "Kinpage",
				TwitterUsername:  "alice",
				GithubUsername:   "alice-smith",
				TelegramUsername: "alice_tg",
				MastodonUsername: "@alice@social.example",
				DiscordLink:      "https://discord.gg/xyz",
			}
			article := store.Article{
				ID:      "POST1",
				SiteID:  "S",
				Title:   "Hello Social",
				Content: "Body text.",
				Created: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC),
			}
			tplDir := filepath.Join(builtinsRoot, tc.rel)
			if err := RenderWithTemplate(dir, site, []store.Article{article}, tplDir); err != nil {
				t.Fatalf("render %s: %v", tc.name, err)
			}
			for _, pageRel := range []string{"index.html", filepath.Join("POST1", "index.html")} {
				raw, err := os.ReadFile(filepath.Join(dir, pageRel))
				if err != nil {
					t.Fatalf("read %s %s: %v", tc.name, pageRel, err)
				}
				htmlStr := string(raw)
				if strings.Contains(htmlStr, "planet-social-extra") {
					t.Errorf("%s %s triggered unstyled planet-social-extra fallback", tc.name, pageRel)
				}
				for _, want := range wantLinks {
					if !strings.Contains(htmlStr, want) {
						t.Errorf("%s %s missing social link %s", tc.name, pageRel, want)
					}
				}
			}
			if tc.name == "plain" {
				raw, err := os.ReadFile(filepath.Join(dir, "POST1", "index.html"))
				if err != nil {
					t.Fatal(err)
				}
				htmlStr := string(raw)
				colophonIdx := strings.Index(htmlStr, `class="article-colophon"`)
				footerIdx := strings.Index(htmlStr, `<footer id="footer"`)
				if colophonIdx < 0 || footerIdx < 0 || colophonIdx > footerIdx {
					t.Errorf("plain article colophon should appear inside main before footer (colophon=%d footer=%d)", colophonIdx, footerIdx)
				}
			}
		})

		t.Run(tc.name+"_unbound", func(t *testing.T) {
			dir := t.TempDir()
			site := store.Site{ID: "S", Name: "Kinpage"}
			article := store.Article{
				ID:      "POST1",
				SiteID:  "S",
				Title:   "No Social",
				Content: "Body text.",
				Created: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC),
			}
			tplDir := filepath.Join(builtinsRoot, tc.rel)
			if err := RenderWithTemplate(dir, site, []store.Article{article}, tplDir); err != nil {
				t.Fatalf("render %s unbound: %v", tc.name, err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "POST1", "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			htmlStr := string(raw)
			if strings.Contains(htmlStr, "planet-social-extra") || strings.Contains(htmlStr, `class="article-colophon"`) || strings.Contains(htmlStr, `class="article-social"`) {
				t.Errorf("%s unbound article should not render empty social container", tc.name)
			}
		})
	}
}
