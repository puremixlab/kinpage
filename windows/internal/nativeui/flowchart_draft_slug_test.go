package nativeui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"windows/internal/preview"
	"windows/internal/store"
)

func TestSplitAndParseFlowchartMarkdown(t *testing.T) {
	md := "# 发布流程\n\n```mermaid\nflowchart LR\n  A([写作草稿]) --> B{检查通过?}\n  B -->|是| C[发布到 IPFS]\n  B -.->|否| D[继续修改]\n```\n\n```go\nfmt.Println(\"plain code\")\n```\n"
	segs := preview.SplitMarkdownFlowcharts(md)
	if len(segs) != 3 {
		t.Fatalf("expected 3 segments (md, flowchart, md), got %d", len(segs))
	}
	if !segs[1].IsFlowchart {
		t.Fatal("expected middle segment to be detected as flowchart")
	}
	d := preview.ParseFlowchart(segs[1].Content)
	if d == nil {
		t.Fatal("expected flowchart diagram to parse")
	}
	if d.Dir != preview.FlowDirLR {
		t.Fatalf("dir = %v, want LR", d.Dir)
	}
	if len(d.Nodes) != 4 || len(d.Edges) != 3 {
		t.Fatalf("got %d nodes and %d edges, want 4 and 3", len(d.Nodes), len(d.Edges))
	}
	if d.ByID["A"].Shape != preview.FlowShapeStadium || d.ByID["B"].Shape != preview.FlowShapeDiamond {
		t.Fatalf("unexpected shapes: A=%v B=%v", d.ByID["A"].Shape, d.ByID["B"].Shape)
	}
	if d.Edges[1].Label != "是" || d.Edges[2].Style != preview.FlowEdgeDashed || d.Edges[2].Label != "否" {
		t.Fatalf("unexpected edge metadata: %+v", d.Edges)
	}
}

func TestArticleReaderRendersFlowchartAndEditorCustomSlug(t *testing.T) {
	now := time.Now()
	flowMD := "下面是一张完整的本地写作到发布流程图：\n\n```flowchart\nflowchart LR\n  A([起草文章]) --> B{配置 Slug?}\n  B -->|是| C[自定义路径]\n  B -->|否| D[默认编号]\n  C --> E((发布 IPFS))\n  D --> E\n```\n\n正文依然可以继续写普通段落与列表。\n"
	backend := &fakeBackend{
		holdPublishes: true,
		sites:         []store.Site{{ID: "s1", Name: "山野通信", Created: now}},
		articles: []store.Article{{
			ID:       "a1",
			SiteID:   "s1",
			Title:    "Flowchart 渲染示例",
			Slug:     "flowchart-demo",
			Content:  flowMD,
			Created:  now,
			Modified: now,
		}},
	}

	app := New(backend)
	app.openArticleForRead("s1", "a1")
	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()
	if _, ok := tt.Find("Flowchart"); !ok {
		t.Fatal("expected Flowchart card header in article reader")
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "flowchart-article-light.png", tt)
		tt.SetDark(true)
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
		savePNG(t, dir, "flowchart-article-dark.png", tt)
		tt.SetDark(false)
		tt.Frame()
	}

	// Test custom slug in editor draft metadata & publish flow.
	app.startNewDraft("s1")
	app.editorTitle = "带自定义路径的新文章"
	app.editorSlug = "Custom-Slug-2026"
	app.editorMetaOpen = true
	tt.Frame()
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		savePNG(t, dir, "editor-draft-slug.png", tt)
	}
	if !app.isEditorDirty() {
		t.Fatal("expected editor to be dirty after setting custom slug")
	}
	if !app.saveCurrentDraft() {
		t.Fatalf("saveCurrentDraft failed: %s", app.statusText)
	}
	if app.editorSlug != "custom-slug-2026" || app.savedSlug != "custom-slug-2026" {
		t.Fatalf("expected normalized saved slug custom-slug-2026, got editor=%q saved=%q", app.editorSlug, app.savedSlug)
	}
	app.publishCurrentDraft()
	if app.editing {
		t.Fatalf("publishCurrentDraft failed: %s", app.statusText)
	}
	if !app.HasPendingPublications() {
		t.Fatal("expected publishCurrentDraft to automatically trigger site publication")
	}
	app.Close()
	var found bool
	for _, a := range backend.articles {
		if a.Title == "带自定义路径的新文章" && a.Slug == "custom-slug-2026" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected published article with slug custom-slug-2026, got %+v", backend.articles)
	}
}

func TestEditorDragDropBatchAttachments(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now}},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click("山野通信"); err != nil {
		t.Fatalf("select site: %v", err)
	}
	app.startNewDraft("s1")
	app.editorTitle = "批量图片文章"
	app.editorBuffer.Edit(editor.Edit{Start: 0, End: 0, Text: "第一段文字"})
	app.handleEditorDroppedFiles([]string{`C:\pics\photo1.png`, `C:\pics\photo2.jpg`, `C:\docs\spec.pdf`})

	if len(app.editorAttachments) != 3 {
		t.Fatalf("expected 3 attachments in editorAttachments, got %+v", app.editorAttachments)
	}
	body := app.editorBuffer.String()
	for _, want := range []string{"![photo1.png](photo1.png)", "![photo2.jpg](photo2.jpg)", "[spec.pdf](spec.pdf)"} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in editor body, got:\n%s", want, body)
		}
	}
}
