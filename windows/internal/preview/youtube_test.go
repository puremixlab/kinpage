package preview

import (
	"strings"
	"testing"
)

func TestYouTubeAutoEmbed(t *testing.T) {
	html, err := Markdown("Intro\n\nhttps://www.youtube.com/watch?v=dQw4w9WgXcQ\n\nOutro")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ") {
		t.Fatalf("expected youtube-nocookie embed iframe, got: %s", html)
	}

	shortHTML, err := Markdown("https://youtu.be/dQw4w9WgXcQ")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(shortHTML, "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ") {
		t.Fatalf("expected youtu.be embed iframe, got: %s", shortHTML)
	}

	// Non-YouTube or invalid ID must NOT become an iframe.
	safeHTML, err := Markdown("https://www.youtube.com/watch?v=invalid!id\n\nhttps://example.com/watch?v=dQw4w9WgXcQ")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(safeHTML, "<iframe") {
		t.Fatalf("unexpected iframe for invalid/non-youtube URL: %s", safeHTML)
	}
}

func TestYouTubeEmbedVariantsAndSecurity(t *testing.T) {
	cases := []struct {
		name     string
		markdown string
		wantID   string
		wantText string
	}{
		{
			name:     "single newline without blank line",
			markdown: "看看这个视频：\nhttps://www.youtube.com/watch?v=dQw4w9WgXcQ\n正文继续",
			wantID:   "dQw4w9WgXcQ",
		},
		{
			name:     "reordered query params with ampersand",
			markdown: "https://www.youtube.com/watch?si=abc123&v=dQw4w9WgXcQ&t=42s",
			wantID:   "dQw4w9WgXcQ",
		},
		{
			name:     "youtube live url",
			markdown: "https://www.youtube.com/live/dQw4w9WgXcQ?feature=share",
			wantID:   "dQw4w9WgXcQ",
		},
		{
			name:     "markdown link syntax",
			markdown: "[发布会回放](https://youtu.be/dQw4w9WgXcQ?si=xyz)",
			wantID:   "dQw4w9WgXcQ",
			wantText: `title="发布会回放"`,
		},
		{
			name:     "markdown image syntax with youtube url",
			markdown: "![演示视频](https://www.youtube.com/shorts/dQw4w9WgXcQ)",
			wantID:   "dQw4w9WgXcQ",
			wantText: `title="演示视频"`,
		},
		{
			name:     "official youtube iframe embed",
			markdown: `<iframe width="560" height="315" src="https://www.youtube.com/embed/dQw4w9WgXcQ?si=test" title="Demo Video" frameborder="0" allowfullscreen></iframe>`,
			wantID:   "dQw4w9WgXcQ",
			wantText: `title="Demo Video"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Markdown(tc.markdown)
			if err != nil {
				t.Fatalf("Markdown failed: %v", err)
			}
			wantSrc := "https://www.youtube-nocookie.com/embed/" + tc.wantID
			if !strings.Contains(got, wantSrc) {
				t.Fatalf("expected %q in rendered HTML, got: %s", wantSrc, got)
			}
			if !strings.Contains(got, "#YouTube") {
				t.Fatalf("expected #YouTube video badge in rendered HTML, got: %s", got)
			}
			if tc.wantText != "" && !strings.Contains(got, tc.wantText) {
				t.Fatalf("expected %q in rendered HTML, got: %s", tc.wantText, got)
			}
		})
	}

	// Code fences must not be converted into iframes.
	fenced, err := Markdown("```markdown\nhttps://www.youtube.com/watch?v=dQw4w9WgXcQ\n```")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fenced, "<iframe") {
		t.Fatalf("code fence should not be converted to iframe: %s", fenced)
	}

	// Arbitrary non-YouTube iframe must remain stripped by Goldmark.
	unsafeIframe, err := Markdown(`<iframe src="https://evil.example/embed/dQw4w9WgXcQ"></iframe>`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(unsafeIframe, "<iframe") {
		t.Fatalf("non-YouTube iframe must not pass through: %s", unsafeIframe)
	}
}
