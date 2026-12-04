package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/egoist/mygo"
	"windows/internal/backup"
	"windows/internal/nativeui"
	"windows/internal/publicgateway"
	"windows/internal/services"
	"windows/internal/sitegen"
	"windows/internal/store"
)

const appTelegramToken = "123456789:" + "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghi"

type appTelegramAPI struct {
	sends, edits, resolves int
	texts                  []string
	parseModes             []string
}

func (a *appTelegramAPI) ResolveChat(token, target string) (services.TelegramChat, error) {
	a.resolves++
	id := target
	if target == "@example" {
		id = "-100123456789"
	}
	return services.TelegramChat{ID: id, Title: "Example", Type: "channel"}, nil
}
func (a *appTelegramAPI) Send(token, target, text string) (int64, error) {
	return a.SendFormatted(token, target, text, "")
}
func (a *appTelegramAPI) SendFormatted(token, target, text, parseMode string) (int64, error) {
	a.sends++
	a.texts = append(a.texts, text)
	a.parseModes = append(a.parseModes, parseMode)
	return int64(a.sends), nil
}
func (a *appTelegramAPI) Edit(token, target string, id int64, text string) error {
	return a.EditFormatted(token, target, id, text, "")
}
func (a *appTelegramAPI) EditFormatted(token, target string, id int64, text, parseMode string) error {
	a.edits++
	a.texts = append(a.texts, text)
	a.parseModes = append(a.parseModes, parseMode)
	return nil
}
func telegramLibrary(t *testing.T) (*Library, *appTelegramAPI, string, store.Site) {
	t.Helper()
	root := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, root)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	api := &appTelegramAPI{}
	lib := &Library{telegramAPI: api}
	site, err := lib.CreateSite("Site", "")
	if err != nil {
		t.Fatal(err)
	}
	return lib, api, root, site
}

func TestTelegramConfigurationIsPrivateAndSiteScoped(t *testing.T) {
	lib, api, root, site := telegramLibrary(t)
	other, err := lib.CreateSite("Other", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = lib.ConfigureTelegram(site.ID, "@example", appTelegramToken); err != nil {
		t.Fatal(err)
	}
	if api.sends != 0 || api.edits != 0 {
		t.Fatal("configuration sent a message")
	}
	info, err := lib.TelegramInfo(site.ID)
	if err != nil || !info.Configured || info.ChatID != "-100123456789" {
		t.Fatalf("info: %+v %v", info, err)
	}
	raw, _ := json.Marshal(info)
	if strings.Contains(string(raw), appTelegramToken) || strings.Contains(string(raw), "token") {
		t.Fatal("secret exposed to UI")
	}
	otherInfo, err := lib.TelegramInfo(other.ID)
	if err != nil || otherInfo.Configured {
		t.Fatalf("cross-site config: %+v %v", otherInfo, err)
	}
	data, err := os.ReadFile(filepath.Join(root, "integrations", "telegram", site.ID+".dat"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), appTelegramToken) {
		t.Fatal("plaintext token on disk")
	}
	if err = lib.ConfigureTelegram(site.ID, "-100999", ""); err == nil {
		t.Fatal("saved token reused for changed destination")
	}
	if err = lib.DisableTelegram(site.ID); err != nil {
		t.Fatal(err)
	}
	info, err = lib.TelegramInfo(site.ID)
	if err != nil || info.Configured {
		t.Fatalf("disable: %+v %v", info, err)
	}
}

func TestTelegramRetryRequiresPublishedSnapshotAndSkipsDrafts(t *testing.T) {
	lib, api, _, site := telegramLibrary(t)
	app := nativeui.New(lib)
	lib.publicGateway = app.PublicGateway
	post, err := lib.SaveArticle(site.ID, "", "Published title", "Public **summary**.")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = lib.SaveDraft(site.ID, "", "", "Private draft", "Do not send this"); err != nil {
		t.Fatal(err)
	}
	if err = lib.ConfigureTelegram(site.ID, "@example", appTelegramToken); err != nil {
		t.Fatal(err)
	}
	if _, err = lib.RetryTelegram(site.ID); err == nil || api.sends != 0 {
		t.Fatal("unpublished content sent")
	}
	s, _ := lib.open()
	snapshot, _, _, _ := s.PublicationSnapshot(site.ID)
	if _, err = s.SetPublishedRevision(site.ID, "k51-test", "bafy-test", snapshot.ContentRevision); err != nil {
		t.Fatal(err)
	}
	if n, err := lib.RetryTelegram(site.ID); err != nil || n != 1 {
		t.Fatalf("retry: %d %v", n, err)
	}
	if len(api.texts) != 1 || !strings.Contains(api.texts[0], "Public <b>summary</b>.") || !strings.HasSuffix(api.texts[0], "https://ethna.me/ipns/k51-test/"+post.ID+"/") {
		t.Fatalf("message: %q", api.texts)
	}
	if n, err := lib.RetryTelegram(site.ID); err != nil || n != 0 {
		t.Fatalf("duplicate: %d %v", n, err)
	}
	app.SetPublicGateway(publicgateway.Aleph)
	if n, err := lib.RetryTelegram(site.ID); err != nil || n != 1 || api.sends != 1 || api.edits != 1 {
		t.Fatalf("gateway change: count=%d sends=%d edits=%d err=%v", n, api.sends, api.edits, err)
	}
	if want := "https://ipfs.aleph.cloud/ipns/k51-test/" + post.ID + "/"; !strings.HasSuffix(api.texts[1], want) {
		t.Fatalf("edited message = %q, want link %q", api.texts[1], want)
	}
	if _, err = lib.SaveArticle(site.ID, post.ID, "Unpublished secret", "Private change"); err != nil {
		t.Fatal(err)
	}
	if _, err = lib.RetryTelegram(site.ID); err == nil || api.edits != 1 {
		t.Fatal("unpublished update sent")
	}
}

func TestTelegramPostsUsePlainSummaryAndGatewayLinks(t *testing.T) {
	posts, err := telegramPosts("", store.Site{ID: "site", Domain: "example.eth", IPNS: "k51-test"}, []store.Article{
		{ID: "post", SiteID: "site", Slug: "hello", Title: "A <title>", Content: "Hello **world** &amp; [link](https://example.com).\n\n<script>secret</script>\n\nNext."},
		{ID: "page", SiteID: "site", ArticleType: 1, Title: "Page"},
	})
	if err != nil || len(posts) != 1 {
		t.Fatalf("posts: %+v %v", posts, err)
	}
	if posts[0].ParseMode != "HTML" {
		t.Fatalf("expected HTML parse mode, got %q", posts[0].ParseMode)
	}
	text := posts[0].Text
	for _, want := range []string{
		"<b>A &lt;title&gt;</b>",
		"Hello <b>world</b> &amp; <a href=\"https://example.com\">link</a>.",
		"Next.",
		"https://example.ethna.me/hello/",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q: %q", want, text)
		}
	}
	if strings.Contains(text, "secret") || strings.Contains(text, "**") {
		t.Fatalf("markup leaked: %s", text)
	}
	posts, err = telegramPosts("", store.Site{ID: "site", IPNS: "k51-test"}, []store.Article{{ID: "post", SiteID: "site", Title: strings.Repeat("😀", 5000), Content: strings.Repeat("😀", 5000)}})
	if err != nil || len(utf16.Encode([]rune(posts[0].Text))) > 4096 || !strings.HasSuffix(posts[0].Text, "/post/") {
		t.Fatalf("oversized message: %v", err)
	}
}

func TestTelegramFormattedMarkdownPreservesStructureAndClosesTruncatedTags(t *testing.T) {
	md := strings.Join([]string{
		"## 小节标题",
		"",
		"包含 *斜体*、~~删除线~~ 和 `inline_code`。",
		"",
		"> 这是一段引用",
		"",
		"- 第一条",
		"- 第二条",
		"",
		"```go",
		"fmt.Println(\"<hi>\")",
		"```",
	}, "\n")
	summary, err := telegramSummary(md)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<b>小节标题</b>",
		"<i>斜体</i>",
		"<s>删除线</s>",
		"<code>inline_code</code>",
		"<blockquote>这是一段引用</blockquote>",
		"• 第一条\n• 第二条",
		"<pre>fmt.Println(&quot;&lt;hi&gt;&quot;)</pre>",
	} {
		// Note: escapeTelegramHTML escapes <, >, & (not quotes outside attributes).
		wantNorm := strings.ReplaceAll(want, "&quot;", `"`)
		if !strings.Contains(summary, wantNorm) {
			t.Fatalf("missing %q in formatted summary:\n%s", wantNorm, summary)
		}
	}

	// Truncation inside an open <b><a href="...">...</a></b> must close tags cleanly.
	longLink := "**[" + strings.Repeat("长标题", 350) + "](https://example.com/long)**"
	truncated, err := telegramSummaryHTML(longLink, 40, 300)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(truncated, "</a></b>") || !strings.Contains(truncated, "…") {
		t.Fatalf("expected clean closing tags after truncation, got: %q", truncated)
	}
}

func TestTelegramPublicationUsesCapturedSnapshot(t *testing.T) {
	lib, api, root, site := telegramLibrary(t)
	post, err := lib.SaveArticle(site.ID, "", "Public title", "Public body")
	if err != nil {
		t.Fatal(err)
	}
	if err = lib.ConfigureTelegram(site.ID, "@example", appTelegramToken); err != nil {
		t.Fatal(err)
	}
	s, _ := lib.open()
	snapshot, articles, _, err := s.PublicationSnapshot(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.IPNS = "k51-test"
	if _, err = lib.SaveArticle(site.ID, post.ID, "Unpublished secret", "Private change"); err != nil {
		t.Fatal(err)
	}
	if warning := lib.syncPublishedTelegram(root, snapshot, articles, nil); warning != "" {
		t.Fatal(warning)
	}
	if api.sends != 1 || strings.Contains(api.texts[0], "secret") || !strings.Contains(api.texts[0], "Public title") {
		t.Fatalf("wrong snapshot: %q", api.texts)
	}
	if want := "https://ethna.me/ipns/k51-test/" + post.ID + "/"; !strings.HasSuffix(api.texts[0], want) {
		t.Fatalf("Telegram message = %q, want link %q", api.texts[0], want)
	}
	dir := t.TempDir()
	if err = sitegen.Render(dir, snapshot, articles); err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if strings.Contains(string(data), appTelegramToken) || strings.Contains(string(data), "-100123456789") {
			t.Errorf("private config in public file %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTelegramTargetChangesResetHistoryAndDeletionCleansConfig(t *testing.T) {
	lib, _, root, site := telegramLibrary(t)
	if err := lib.ConfigureTelegram(site.ID, "@example", appTelegramToken); err != nil {
		t.Fatal(err)
	}
	cfg, _ := services.LoadTelegramConfig(root, site.ID)
	cfg.Messages = map[string]services.TelegramMessage{"post": {MessageID: 42, Hash: strings.Repeat("a", 64)}}
	if err := services.SaveTelegramConfig(root, site.ID, cfg); err != nil {
		t.Fatal(err)
	}
	rotated := "123456789:" + strings.Repeat("b", 35)
	if err := lib.ConfigureTelegram(site.ID, cfg.ChatID, rotated); err != nil {
		t.Fatal(err)
	}
	info, _ := lib.TelegramInfo(site.ID)
	if info.SyncedCount != 1 {
		t.Fatal("token rotation erased history")
	}
	if err := lib.ConfigureTelegram(site.ID, "-100987654321", rotated); err != nil {
		t.Fatal(err)
	}
	info, _ = lib.TelegramInfo(site.ID)
	if info.SyncedCount != 0 || info.ChatID != "-100987654321" {
		t.Fatalf("old destination history retained: %+v", info)
	}
	if err := lib.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if err := lib.PermanentlyDeleteSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "integrations", "telegram", site.ID+".dat")); !os.IsNotExist(err) {
		t.Fatalf("config survived deletion: %v", err)
	}
}

func TestTelegramImportedArticleUsesPublishedSlug(t *testing.T) {
	raw := []byte(`{"id":"11111111-1111-4111-8111-111111111111","name":"Imported","ipns":"k51-test","created":0,"templateName":"Plain","articles":[{"id":"22222222-2222-4222-8222-222222222222","title":"Imported post","content":"Body","slug":"hello","created":0}]}`)
	parsed, err := backup.ParseMetadata(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Articles[0].Slug != "" {
		t.Fatal("fixture must exercise raw metadata overlay")
	}
	posts, err := telegramSnapshotPosts(publicgateway.Aleph, parsed.Site, parsed.Articles, parsed.Raw)
	if err != nil || len(posts) != 1 || !strings.HasSuffix(posts[0].Text, "https://ipfs.aleph.cloud/ipns/k51-test/hello/") {
		t.Fatalf("imported gateway link: %+v %v", posts, err)
	}
	if parsed.Articles[0].Slug != "" {
		t.Fatal("mutated source snapshot")
	}
}

func TestTelegramCorruptConfigurationCanBeDisabled(t *testing.T) {
	lib, _, root, site := telegramLibrary(t)
	if err := lib.ConfigureTelegram(site.ID, "@example", appTelegramToken); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "integrations", "telegram", site.ID+".dat")
	if err := os.WriteFile(path, []byte("invalid encrypted configuration"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.TelegramInfo(site.ID); err == nil {
		t.Fatal("corrupt configuration accepted")
	}
	if err := lib.DisableTelegram(site.ID); err != nil {
		t.Fatal(err)
	}
	info, err := lib.TelegramInfo(site.ID)
	if err != nil || info.Configured {
		t.Fatalf("recovery failed: %+v %v", info, err)
	}
}

func TestTelegramSummaryPreservesYouTubeWatchURL(t *testing.T) {
	summary, err := telegramSummary("看看这个视频：\nhttps://www.youtube.com/watch?v=dQw4w9WgXcQ\n\n结尾段落")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(summary, "#YouTube") || !strings.Contains(summary, "https://www.youtube.com/watch?v=dQw4w9WgXcQ") {
		t.Fatalf("expected #YouTube and watch URL in Telegram summary, got: %q", summary)
	}

	iframeSummary, err := telegramSummary(`<iframe src="https://www.youtube.com/embed/M7lc1UVf-VE" title="API Demo"></iframe>`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(iframeSummary, "https://www.youtube.com/watch?v=M7lc1UVf-VE") || !strings.Contains(iframeSummary, "API Demo") {
		t.Fatalf("expected watch URL and title for iframe embed in Telegram summary, got: %q", iframeSummary)
	}
}
