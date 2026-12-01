package preview

import (
	"fmt"
	stdhtml "html"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"
)

type MarkdownSegment struct {
	IsFlowchart bool
	Content     string
	RawBlock    string
}

type FlowDirection int

const (
	FlowDirTD FlowDirection = iota
	FlowDirBT
	FlowDirLR
	FlowDirRL
)

type FlowShape int

const (
	FlowShapeRect FlowShape = iota
	FlowShapeStadium
	FlowShapeDiamond
	FlowShapeCircle
)

type FlowEdgeStyle int

const (
	FlowEdgeSolid FlowEdgeStyle = iota
	FlowEdgeDashed
	FlowEdgeThick
	FlowEdgePlain
)

type FlowRect struct {
	X float32
	Y float32
	W float32
	H float32
}

type FlowNode struct {
	ID    string
	Label string
	Shape FlowShape
	Layer int
	Order int
	Rect  FlowRect
}

type FlowEdge struct {
	From  string
	To    string
	Label string
	Style FlowEdgeStyle
}

type FlowchartDiagram struct {
	Dir    FlowDirection
	Nodes  []*FlowNode
	ByID   map[string]*FlowNode
	Edges  []FlowEdge
	Width  float32
	Height float32
}

var flowchartCodeBlockRegex = regexp.MustCompile(`(?is)<pre><code class="language-(flowchart|mermaid)">([\s\S]*?)</code></pre>`)

// RenderFlowchartsHTML replaces fenced flowchart / Mermaid flowchart HTML code
// blocks with self-contained inline SVG diagrams so generated static HTML pages
// render flowcharts offline without external scripts.
func RenderFlowchartsHTML(renderedHTML string) string {
	return flowchartCodeBlockRegex.ReplaceAllStringFunc(renderedHTML, func(match string) string {
		subs := flowchartCodeBlockRegex.FindStringSubmatch(match)
		if len(subs) < 3 {
			return match
		}
		lang := strings.ToLower(strings.TrimSpace(subs[1]))
		src := stdhtml.UnescapeString(subs[2])
		if lang == "mermaid" && !LooksLikeFlowchartSource(src) {
			return match
		}
		diagram := ParseFlowchart(src)
		if diagram == nil {
			return match
		}
		return RenderFlowchartSVG(diagram)
	})
}

// RenderFlowchartSVG renders a laid-out flowchart diagram as a responsive,
// self-contained HTML figure with inline SVG.
func RenderFlowchartSVG(d *FlowchartDiagram) string {
	if d == nil || len(d.Nodes) == 0 {
		return ""
	}
	w := d.Width
	if w < 320 {
		w = 320
	}
	ox := (w - d.Width) / 2
	h := d.Height

	var b strings.Builder
	b.WriteString(`<figure class="kinpage-flowchart" style="margin:20px 0;border:1px solid rgba(127,127,127,0.22);border-radius:10px;overflow-x:auto;background:rgba(127,127,127,0.04);">`)
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.1f %.1f" width="%.0f" height="%.0f" role="img" aria-label="Flowchart" style="display:block;max-width:100%%;height:auto;margin:0 auto;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'PingFang SC','Microsoft YaHei',sans-serif;">`, w, h, w, h)
	b.WriteString(`<style>.kf-edge{fill:none;stroke:#64748b;stroke-linecap:round;stroke-linejoin:round}.kf-arrow{fill:#64748b}.kf-node{fill:#ffffff;stroke:#cbd5e1;stroke-width:1}.kf-diamond{fill:rgba(59,130,246,0.10);stroke:rgba(59,130,246,0.58);stroke-width:1.1}.kf-text{fill:#1e293b;font-size:12.5px;font-weight:500}.kf-label-bg{fill:#f8fafc;stroke:#cbd5e1;stroke-width:0.75}.kf-label-text{fill:#475569;font-size:11px}@media (prefers-color-scheme:dark){.kf-edge{stroke:#94a3b8}.kf-arrow{fill:#94a3b8}.kf-node{fill:#262930;stroke:rgba(255,255,255,0.22)}.kf-diamond{fill:rgba(96,165,250,0.14);stroke:rgba(96,165,250,0.65)}.kf-text{fill:#f1f5f9}.kf-label-bg{fill:#1e2026;stroke:rgba(255,255,255,0.18)}.kf-label-text{fill:#cbd5e1}}</style>`)

	// 1. Draw edges and arrowheads.
	for _, e := range d.Edges {
		from := d.ByID[e.From]
		to := d.ByID[e.To]
		if from == nil || to == nil {
			continue
		}
		x0, y0, x1, y1 := FlowEdgeEndpoints(d.Dir, from.Rect, to.Rect)
		x0 += ox
		x1 += ox
		pts, labelX, labelY := FlowEdgeRoute(d.Dir, x0, y0, x1, y1)

		strokeW := float32(1.4)
		if e.Style == FlowEdgeThick {
			strokeW = 2.4
		}
		drawPts := pts
		if e.Style != FlowEdgePlain {
			drawPts = TrimFlowPolylineEnd(pts, 5.5)
		}
		var ptStr strings.Builder
		for i, pt := range drawPts {
			if i > 0 {
				ptStr.WriteByte(' ')
			}
			fmt.Fprintf(&ptStr, "%.1f,%.1f", pt[0], pt[1])
		}
		dashAttr := ""
		if e.Style == FlowEdgeDashed {
			dashAttr = ` stroke-dasharray="5 4"`
		}
		fmt.Fprintf(&b, `<polyline class="kf-edge" points="%s" stroke-width="%.1f"%s/>`, ptStr.String(), strokeW, dashAttr)

		if e.Style != FlowEdgePlain && len(pts) >= 2 {
			prev := pts[len(pts)-2]
			last := pts[len(pts)-1]
			if poly := svgArrowHeadPoints(prev[0], prev[1], last[0], last[1]); poly != "" {
				fmt.Fprintf(&b, `<polygon class="kf-arrow" points="%s"/>`, poly)
			}
		}

		if e.Label != "" {
			lw := estimateEdgeLabelWidth(e.Label)
			lh := float32(18)
			fmt.Fprintf(&b, `<rect class="kf-label-bg" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4"/>`,
				labelX-lw/2-6, labelY-lh/2, lw+12, lh)
			fmt.Fprintf(&b, `<text class="kf-label-text" x="%.1f" y="%.1f" text-anchor="middle" dominant-baseline="central">%s</text>`,
				labelX, labelY, stdhtml.EscapeString(e.Label))
		}
	}

	// 2. Draw nodes and centered labels.
	for _, n := range d.Nodes {
		r := FlowRect{X: ox + n.Rect.X, Y: n.Rect.Y, W: n.Rect.W, H: n.Rect.H}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		switch n.Shape {
		case FlowShapeDiamond:
			fmt.Fprintf(&b, `<polygon class="kf-diamond" points="%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f"/>`,
				cx, r.Y, r.X+r.W, cy, cx, r.Y+r.H, r.X, cy)
		case FlowShapeCircle:
			fmt.Fprintf(&b, `<circle class="kf-node" cx="%.1f" cy="%.1f" r="%.1f"/>`, cx, cy, r.W/2)
		case FlowShapeStadium:
			fmt.Fprintf(&b, `<rect class="kf-node" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f"/>`,
				r.X, r.Y, r.W, r.H, r.H/2)
		default:
			fmt.Fprintf(&b, `<rect class="kf-node" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="8"/>`,
				r.X, r.Y, r.W, r.H)
		}
		label := TruncateFlowLabel(n.Label, 28)
		fmt.Fprintf(&b, `<text class="kf-text" x="%.1f" y="%.1f" text-anchor="middle" dominant-baseline="central">%s</text>`,
			cx, cy, stdhtml.EscapeString(label))
	}

	b.WriteString(`</svg></figure>`)
	return b.String()
}

func svgArrowHeadPoints(x0, y0, x1, y1 float32) string {
	dx, dy := x1-x0, y1-y0
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		return ""
	}
	ux, uy := dx/dist, dy/dist
	px, py := -uy, ux
	const arrowLen, arrowHalfW = float32(7.5), float32(4.0)
	bx, by := x1-ux*arrowLen, y1-uy*arrowLen
	return fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f",
		x1, y1, bx+px*arrowHalfW, by+py*arrowHalfW, bx-px*arrowHalfW, by-py*arrowHalfW)
}

func estimateEdgeLabelWidth(s string) float32 {
	var units float32
	for _, r := range s {
		if r > 127 {
			units += 11.5
		} else {
			units += 6.4
		}
	}
	if units < 14 {
		units = 14
	}
	return units
}

// SplitMarkdownFlowcharts splits a Markdown document into standard Markdown
// chunks and Mermaid/flowchart fenced code blocks.
func SplitMarkdownFlowcharts(md string) []MarkdownSegment {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	var segs []MarkdownSegment
	var mdBuf []string

	flushMD := func() {
		if len(mdBuf) == 0 {
			return
		}
		text := strings.Join(mdBuf, "\n")
		mdBuf = mdBuf[:0]
		if strings.TrimSpace(text) != "" {
			segs = append(segs, MarkdownSegment{Content: text})
		}
	}

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		fenceChar, fenceLen, info, isFence := parseFenceOpen(trimmed)
		if !isFence {
			mdBuf = append(mdBuf, lines[i])
			continue
		}
		end := i + 1
		for end < len(lines) {
			if isFenceClose(strings.TrimSpace(lines[end]), fenceChar, fenceLen) {
				break
			}
			end++
		}
		if end >= len(lines) {
			mdBuf = append(mdBuf, lines[i:]...)
			break
		}
		body := strings.Join(lines[i+1:end], "\n")
		lang := strings.ToLower(strings.Fields(info)[0])
		if lang == "flowchart" || (lang == "mermaid" && LooksLikeFlowchartSource(body)) {
			flushMD()
			raw := strings.Join(lines[i:end+1], "\n")
			segs = append(segs, MarkdownSegment{
				IsFlowchart: true,
				Content:     body,
				RawBlock:    raw,
			})
		} else {
			mdBuf = append(mdBuf, lines[i:end+1]...)
		}
		i = end
	}
	flushMD()
	return segs
}

func parseFenceOpen(trimmed string) (byte, int, string, bool) {
	if len(trimmed) < 3 {
		return 0, 0, "", false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return 0, 0, "", false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0, "", false
	}
	info := strings.TrimSpace(trimmed[n:])
	if info == "" {
		return 0, 0, "", false
	}
	return ch, n, info, true
}

func isFenceClose(trimmed string, ch byte, minLen int) bool {
	if len(trimmed) < minLen {
		return false
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] != ch {
			return false
		}
	}
	return true
}

func LooksLikeFlowchartSource(body string) bool {
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		low := strings.ToLower(line)
		return strings.HasPrefix(low, "flowchart") || strings.HasPrefix(low, "graph")
	}
	return false
}

// ParseFlowchart parses Mermaid flowchart / graph syntax into a laid-out diagram.
func ParseFlowchart(src string) *FlowchartDiagram {
	d := &FlowchartDiagram{
		Dir:  FlowDirTD,
		ByID: make(map[string]*FlowNode),
	}
	ensureNode := func(id, label string, shape FlowShape, hasExplicit bool) *FlowNode {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil
		}
		if n, ok := d.ByID[id]; ok {
			if hasExplicit {
				n.Label = label
				n.Shape = shape
			}
			return n
		}
		if label == "" {
			label = id
		}
		n := &FlowNode{ID: id, Label: label, Shape: shape}
		d.ByID[id] = n
		d.Nodes = append(d.Nodes, n)
		return n
	}

	for _, rawLine := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if idx := strings.Index(line, "%%"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
			if line == "" {
				continue
			}
		}
		for _, stmt := range splitFlowStatements(line) {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			low := strings.ToLower(stmt)
			if strings.HasPrefix(low, "flowchart") || strings.HasPrefix(low, "graph") {
				fields := strings.Fields(low)
				if len(fields) >= 2 {
					switch fields[1] {
					case "lr":
						d.Dir = FlowDirLR
					case "rl":
						d.Dir = FlowDirRL
					case "bt":
						d.Dir = FlowDirBT
					default:
						d.Dir = FlowDirTD
					}
				}
				continue
			}
			if strings.HasPrefix(low, "subgraph ") || low == "subgraph" || low == "end" ||
				strings.HasPrefix(low, "style ") || strings.HasPrefix(low, "classdef ") ||
				strings.HasPrefix(low, "class ") || strings.HasPrefix(low, "linkstyle ") ||
				strings.HasPrefix(low, "direction ") {
				continue
			}

			tokens := tokenizeFlowChain(stmt)
			if len(tokens) == 0 {
				continue
			}
			var prev *FlowNode
			var pendingEdge *FlowEdge
			for _, tok := range tokens {
				if tok.isOp {
					pendingEdge = &FlowEdge{Label: tok.label, Style: tok.style}
					continue
				}
				id, label, shape, explicit := parseFlowNodeToken(tok.text)
				node := ensureNode(id, label, shape, explicit)
				if node == nil {
					continue
				}
				if prev != nil && pendingEdge != nil {
					pendingEdge.From = prev.ID
					pendingEdge.To = node.ID
					d.Edges = append(d.Edges, *pendingEdge)
				}
				prev = node
				pendingEdge = nil
			}
		}
	}

	if len(d.Nodes) == 0 {
		return nil
	}
	layoutFlowchart(d)
	return d
}

func splitFlowStatements(line string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	inQuote := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '"' {
			inQuote = !inQuote
		} else if !inQuote {
			switch ch {
			case '[', '(', '{':
				depth++
			case ']', ')', '}':
				if depth > 0 {
					depth--
				}
			case ';':
				if depth == 0 {
					out = append(out, cur.String())
					cur.Reset()
					continue
				}
			}
		}
		cur.WriteByte(ch)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

type flowChainToken struct {
	isOp  bool
	text  string
	label string
	style FlowEdgeStyle
}

func tokenizeFlowChain(stmt string) []flowChainToken {
	var out []flowChainToken
	i := 0
	n := len(stmt)
	start := 0
	depth := 0
	inQuote := false

	flushNode := func(end int) {
		txt := strings.TrimSpace(stmt[start:end])
		if txt != "" {
			out = append(out, flowChainToken{text: txt})
		}
	}

	for i < n {
		ch := stmt[i]
		if ch == '"' {
			inQuote = !inQuote
			i++
			continue
		}
		if !inQuote {
			switch ch {
			case '[', '(', '{':
				depth++
				i++
				continue
			case ']', ')', '}':
				if depth > 0 {
					depth--
				}
				i++
				continue
			}
			if depth == 0 {
				if opLen, label, style, ok := matchFlowOperator(stmt[i:]); ok {
					flushNode(i)
					out = append(out, flowChainToken{isOp: true, label: label, style: style})
					i += opLen
					start = i
					continue
				}
			}
		}
		i++
	}
	flushNode(n)
	return out
}

func matchFlowOperator(s string) (consumed int, label string, style FlowEdgeStyle, ok bool) {
	for _, pat := range []struct {
		open, close string
		style       FlowEdgeStyle
	}{
		{"-- ", " -->", FlowEdgeSolid},
		{"-. ", " .->", FlowEdgeDashed},
		{"== ", " ==>", FlowEdgeThick},
	} {
		if strings.HasPrefix(s, pat.open) {
			if idx := strings.Index(s[len(pat.open):], pat.close); idx >= 0 {
				lbl := strings.TrimSpace(s[len(pat.open) : len(pat.open)+idx])
				return len(pat.open) + idx + len(pat.close), cleanFlowLabel(lbl), pat.style, true
			}
		}
	}

	for _, op := range []struct {
		sym   string
		style FlowEdgeStyle
	}{
		{"-.->", FlowEdgeDashed},
		{"==>", FlowEdgeThick},
		{"-->", FlowEdgeSolid},
		{"---", FlowEdgePlain},
		{"->", FlowEdgeSolid},
	} {
		if strings.HasPrefix(s, op.sym) {
			pos := len(op.sym)
			for pos < len(s) && s[pos] == ' ' {
				pos++
			}
			lbl := ""
			if pos < len(s) && s[pos] == '|' {
				if end := strings.IndexByte(s[pos+1:], '|'); end >= 0 {
					lbl = cleanFlowLabel(s[pos+1 : pos+1+end])
					pos = pos + 1 + end + 1
				}
			}
			return pos, lbl, op.style, true
		}
	}
	return 0, "", FlowEdgeSolid, false
}

func parseFlowNodeToken(tok string) (id, label string, shape FlowShape, explicit bool) {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return "", "", FlowShapeRect, false
	}
	for i := 0; i < len(tok); i++ {
		ch := tok[i]
		if ch == '[' || ch == '(' || ch == '{' {
			id = strings.TrimSpace(tok[:i])
			rest := strings.TrimSpace(tok[i:])
			switch {
			case strings.HasPrefix(rest, "((") && strings.HasSuffix(rest, "))") && len(rest) >= 4:
				return id, cleanFlowLabel(rest[2 : len(rest)-2]), FlowShapeCircle, true
			case strings.HasPrefix(rest, "([") && strings.HasSuffix(rest, "])") && len(rest) >= 4:
				return id, cleanFlowLabel(rest[2 : len(rest)-2]), FlowShapeStadium, true
			case strings.HasPrefix(rest, "(") && strings.HasSuffix(rest, ")") && len(rest) >= 2:
				return id, cleanFlowLabel(rest[1 : len(rest)-1]), FlowShapeStadium, true
			case strings.HasPrefix(rest, "{") && strings.HasSuffix(rest, "}") && len(rest) >= 2:
				return id, cleanFlowLabel(rest[1 : len(rest)-1]), FlowShapeDiamond, true
			case strings.HasPrefix(rest, "[") && strings.HasSuffix(rest, "]") && len(rest) >= 2:
				return id, cleanFlowLabel(rest[1 : len(rest)-1]), FlowShapeRect, true
			}
		}
	}
	return tok, tok, FlowShapeRect, false
}

func cleanFlowLabel(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		s = s[1 : len(s)-1]
	}
	s = strings.ReplaceAll(s, "<br/>", " ")
	s = strings.ReplaceAll(s, "<br>", " ")
	return strings.TrimSpace(s)
}

func estimateFlowLabelWidth(s string) float32 {
	var units float32
	for _, r := range s {
		if r > 127 {
			units += 13.0
		} else {
			units += 7.2
		}
	}
	if units < 44 {
		units = 44
	}
	return units
}

func layoutFlowchart(d *FlowchartDiagram) {
	adj := make(map[string][]string, len(d.Nodes))
	inDeg := make(map[string]int, len(d.Nodes))
	for _, n := range d.Nodes {
		inDeg[n.ID] = 0
	}
	for _, e := range d.Edges {
		adj[e.From] = append(adj[e.From], e.To)
		inDeg[e.To]++
	}

	assigned := make(map[string]bool, len(d.Nodes))
	layerOf := make(map[string]int, len(d.Nodes))
	queue := make([]string, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		if inDeg[n.ID] == 0 {
			queue = append(queue, n.ID)
			assigned[n.ID] = true
			layerOf[n.ID] = 0
		}
	}
	for len(assigned) < len(d.Nodes) {
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, nxt := range adj[cur] {
				if layerOf[nxt] < layerOf[cur]+1 && !assigned[nxt] {
					layerOf[nxt] = layerOf[cur] + 1
				}
				inDeg[nxt]--
				if inDeg[nxt] <= 0 && !assigned[nxt] {
					assigned[nxt] = true
					queue = append(queue, nxt)
				}
			}
		}
		for _, n := range d.Nodes {
			if !assigned[n.ID] {
				assigned[n.ID] = true
				queue = append(queue, n.ID)
				break
			}
		}
	}

	maxLayer := 0
	for _, n := range d.Nodes {
		n.Layer = layerOf[n.ID]
		if n.Layer > maxLayer {
			maxLayer = n.Layer
		}
	}
	if d.Dir == FlowDirBT || d.Dir == FlowDirRL {
		for _, n := range d.Nodes {
			n.Layer = maxLayer - n.Layer
		}
	}

	layers := make([][]*FlowNode, maxLayer+1)
	for _, n := range d.Nodes {
		n.Order = len(layers[n.Layer])
		layers[n.Layer] = append(layers[n.Layer], n)
	}

	for _, n := range d.Nodes {
		tw := estimateFlowLabelWidth(n.Label)
		w := tw + 30
		h := float32(38)
		switch n.Shape {
		case FlowShapeDiamond:
			w = max(tw+52, 104)
			h = 54
		case FlowShapeCircle:
			side := max(tw+26, 56)
			if side > 92 {
				side = 92
			}
			w, h = side, side
		case FlowShapeStadium:
			w = tw + 36
			h = 38
		}
		if w > 220 {
			w = 220
		}
		n.Rect = FlowRect{W: w, H: h}
	}

	const (
		padX     = float32(28)
		padY     = float32(24)
		colGap   = float32(42)
		rowGap   = float32(48)
		horizGap = float32(64)
		vertGap  = float32(26)
	)

	if d.Dir == FlowDirLR || d.Dir == FlowDirRL {
		layerWidths := make([]float32, len(layers))
		layerHeights := make([]float32, len(layers))
		maxColH := float32(0)
		for li, nodes := range layers {
			for i, n := range nodes {
				if n.Rect.W > layerWidths[li] {
					layerWidths[li] = n.Rect.W
				}
				layerHeights[li] += n.Rect.H
				if i > 0 {
					layerHeights[li] += vertGap
				}
			}
			if layerHeights[li] > maxColH {
				maxColH = layerHeights[li]
			}
		}
		curX := padX
		for li, nodes := range layers {
			curY := padY + (maxColH-layerHeights[li])/2
			for _, n := range nodes {
				n.Rect.X = curX + (layerWidths[li]-n.Rect.W)/2
				n.Rect.Y = curY
				curY += n.Rect.H + vertGap
			}
			curX += layerWidths[li] + horizGap
		}
		d.Width = curX - horizGap + padX
		d.Height = maxColH + padY*2
		return
	}

	layerWidths := make([]float32, len(layers))
	layerHeights := make([]float32, len(layers))
	maxRowW := float32(0)
	for li, nodes := range layers {
		for i, n := range nodes {
			layerWidths[li] += n.Rect.W
			if i > 0 {
				layerWidths[li] += colGap
			}
			if n.Rect.H > layerHeights[li] {
				layerHeights[li] = n.Rect.H
			}
		}
		if layerWidths[li] > maxRowW {
			maxRowW = layerWidths[li]
		}
	}
	curY := padY
	for li, nodes := range layers {
		curX := padX + (maxRowW-layerWidths[li])/2
		for _, n := range nodes {
			n.Rect.X = curX
			n.Rect.Y = curY + (layerHeights[li]-n.Rect.H)/2
			curX += n.Rect.W + colGap
		}
		curY += layerHeights[li] + rowGap
	}
	d.Width = maxRowW + padX*2
	d.Height = curY - rowGap + padY
}

func TruncateFlowLabel(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes-1]) + "…"
}

func FlowEdgeEndpoints(dir FlowDirection, from, to FlowRect) (x0, y0, x1, y1 float32) {
	if dir == FlowDirLR || dir == FlowDirRL {
		if from.X <= to.X {
			return from.X + from.W, from.Y + from.H/2, to.X, to.Y + to.H/2
		}
		return from.X, from.Y + from.H/2, to.X + to.W, to.Y + to.H/2
	}
	if from.Y <= to.Y {
		return from.X + from.W/2, from.Y + from.H, to.X + to.W/2, to.Y
	}
	return from.X + from.W/2, from.Y, to.X + to.W/2, to.Y + to.H
}

func FlowEdgeRoute(dir FlowDirection, x0, y0, x1, y1 float32) (pts [][2]float32, labelX, labelY float32) {
	if dir == FlowDirLR || dir == FlowDirRL {
		if math.Abs(float64(y1-y0)) < 1 {
			return [][2]float32{{x0, y0}, {x1, y1}}, (x0 + x1) / 2, y0
		}
		midX := (x0 + x1) / 2
		return [][2]float32{
			{x0, y0},
			{midX, y0},
			{midX, y1},
			{x1, y1},
		}, (midX + x1) / 2, y1
	}
	if math.Abs(float64(x1-x0)) < 1 {
		return [][2]float32{{x0, y0}, {x1, y1}}, x0, (y0 + y1) / 2
	}
	midY := (y0 + y1) / 2
	return [][2]float32{
		{x0, y0},
		{x0, midY},
		{x1, midY},
		{x1, y1},
	}, x1, (midY + y1) / 2
}

func TrimFlowPolylineEnd(pts [][2]float32, trim float32) [][2]float32 {
	if len(pts) < 2 {
		return pts
	}
	out := make([][2]float32, len(pts))
	copy(out, pts)
	last := out[len(out)-1]
	prev := out[len(out)-2]
	dx, dy := last[0]-prev[0], last[1]-prev[1]
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist > trim+1 {
		out[len(out)-1] = [2]float32{
			last[0] - (dx/dist)*trim,
			last[1] - (dy/dist)*trim,
		}
	}
	return out
}
