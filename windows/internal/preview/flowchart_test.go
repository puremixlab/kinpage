package preview

import (
	"strings"
	"testing"
)

func TestMarkdownRendersFlowchartBlocksAsInlineSVG(t *testing.T) {
	md := "前文\n\n```flowchart\nflowchart LR\n  A([起草 <script>]) --> B{检查?}\n  B -->|是| C[发布]\n  B -.->|否| D((修改))\n```\n\n```mermaid\ngraph TD\n  X[开始] ==> Y[结束]\n```\n\n```mermaid\nsequenceDiagram\n  Alice->>Bob: Hi\n```\n"
	htmlOut, err := Markdown(md)
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if strings.Count(htmlOut, `<figure class="kinpage-flowchart"`) != 2 {
		t.Fatalf("expected 2 rendered flowchart SVG figures, got:\n%s", htmlOut)
	}
	if !strings.Contains(htmlOut, `<svg xmlns="http://www.w3.org/2000/svg"`) {
		t.Fatal("expected inline SVG in HTML output")
	}
	if strings.Contains(htmlOut, "<script>") {
		t.Fatal("expected node label HTML to be escaped")
	}
	if !strings.Contains(htmlOut, "起草 &lt;script&gt;") {
		t.Fatal("expected escaped label text inside SVG")
	}
	if !strings.Contains(htmlOut, `stroke-dasharray="5 4"`) {
		t.Fatal("expected dashed edge styling in SVG")
	}
	if !strings.Contains(htmlOut, `<code class="language-mermaid">sequenceDiagram`) {
		t.Fatal("expected non-flowchart mermaid block to remain a code block")
	}
}
