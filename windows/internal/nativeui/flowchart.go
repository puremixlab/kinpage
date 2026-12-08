package nativeui

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	lobemd "github.com/lobehub/lobe-mygo/pkg/markdown"
	"windows/internal/preview"
)

type viewMarkdownSegment struct {
	diagram  *preview.FlowchartDiagram
	fallback string
	video    []preview.YouTubeSegment
}

type viewMarkdownDocument struct {
	source   string
	frame    uint64
	plain    string
	segments []viewMarkdownSegment
}

func (a *App) parsedViewMarkdown(key, text string) viewMarkdownDocument {
	doc, ok := a.markdownDocuments[key]
	if !ok || doc.source != text {
		doc = viewMarkdownDocument{source: text}
		hasRich := false
		for _, part := range preview.SplitMarkdownFlowcharts(text) {
			if part.IsFlowchart {
				hasRich = true
				doc.segments = append(doc.segments, viewMarkdownSegment{diagram: preview.ParseFlowchart(part.Content), fallback: part.RawBlock})
				continue
			}
			segments := preview.SplitMarkdownYouTube(part.Content)
			for i := range segments {
				hasRich = hasRich || segments[i].IsYouTube
				if !segments[i].IsYouTube {
					segments[i].Content = promoteMarkdownImages(segments[i].Content)
				}
			}
			doc.segments = append(doc.segments, viewMarkdownSegment{video: segments})
		}
		if !hasRich {
			doc.segments = nil
			doc.plain = promoteMarkdownImages(text)
		}
	}
	if a.markdownDocuments == nil {
		a.markdownDocuments = make(map[string]viewMarkdownDocument)
	}
	doc.frame = a.markdownFrame
	a.markdownDocuments[key] = doc
	return doc
}

// viewMarkdownWithFlowcharts renders Markdown with native flowcharts and videos.
func (a *App) viewMarkdownWithFlowcharts(c *ui.Context, keyPrefix, md string, props lobemd.MarkdownProps, pal macPalette) {
	doc := a.parsedViewMarkdown(keyPrefix, md)
	if doc.segments == nil {
		lobemd.Markdown(c.Key(keyPrefix), doc.plain, props)
		return
	}

	ui.Column(c).AlignSelf(ui.Stretch).Gap(12).Children(func() {
		for i, seg := range doc.segments {
			segKey := fmt.Sprintf("%s-seg-%d", keyPrefix, i)
			if seg.diagram != nil {
				a.viewFlowchartCard(c, segKey, seg.diagram, pal)
				continue
			}
			if seg.fallback != "" {
				lobemd.Markdown(c.Key(segKey), seg.fallback, props)
				continue
			}
			for j, yt := range seg.video {
				subKey := fmt.Sprintf("%s-yt-%d", segKey, j)
				if yt.IsYouTube {
					a.viewYouTubeCard(c, subKey, yt, pal)
				} else {
					lobemd.Markdown(c.Key(subKey), yt.Content, props)
				}
			}
		}
	})
}

func (a *App) viewFlowchartCard(c *ui.Context, key string, d *preview.FlowchartDiagram, pal macPalette) {
	cardBg := pal.prefsCard
	if !pal.dark && pal.canvas == ui.Hex("#ffffff") {
		cardBg = ui.Hex("#fafbfc")
	}
	edgeColor := pal.secondary.Alpha(0.72)
	nodeBg := pal.canvas
	nodeBorder := pal.controlLine
	if pal.dark {
		nodeBg = ui.Hex("#2a2c32")
		nodeBorder = ui.RGBA(255, 255, 255, 0.18)
	}
	diamondBg := pal.accent.Alpha(0.10)
	diamondBorder := pal.accent.Alpha(0.55)
	labelBg := cardBg

	ui.Column(c.Key(key+"-card")).AlignSelf(ui.Stretch).Radius(10).
		Background(cardBg).Border(0.5, pal.prefsCardBorder).
		Shadow(0, 1, 3, 0, pal.prefsCardShadow).Clip().Children(func() {
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).
			Padding(7, 12, 7, 12).Children(func() {
			ui.Text(c, "Flowchart").Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted)
			ui.Text(c, fmt.Sprintf("%d nodes", len(d.Nodes))).Font(macPlanetFont).FontSize(11).TextColor(pal.muted)
		})
		prefsHairlineH(c, pal)

		ui.ScrollHorizontal(c.Key(key + "-scroll")).AlignSelf(ui.Stretch).Height(d.Height + 12).Children(func() {
			ui.Box(c.Key(key+"-canvas")).Size(max(d.Width, 320), d.Height).Center().Draw(func(p *ui.Painter, bounds ui.Rect) {
				ox := bounds.X + (bounds.W-d.Width)/2
				if ox < bounds.X {
					ox = bounds.X
				}
				oy := bounds.Y

				// 1. Draw edges and arrowheads behind nodes.
				for _, e := range d.Edges {
					from := d.ByID[e.From]
					to := d.ByID[e.To]
					if from == nil || to == nil {
						continue
					}
					x0, y0, x1, y1 := preview.FlowEdgeEndpoints(d.Dir, from.Rect, to.Rect)
					x0 += ox
					y0 += oy
					x1 += ox
					y1 += oy

					pts, labelX, labelY := preview.FlowEdgeRoute(d.Dir, x0, y0, x1, y1)

					strokeW := float32(1.4)
					if e.Style == preview.FlowEdgeThick {
						strokeW = 2.4
					}
					lineCol := edgeColor
					drawPts := pts
					if e.Style != preview.FlowEdgePlain {
						drawPts = preview.TrimFlowPolylineEnd(pts, 5.5)
					}
					if e.Style == preview.FlowEdgeDashed {
						drawDashedPolyline(p, drawPts, strokeW, lineCol)
					} else {
						drawSolidPolyline(p, drawPts, strokeW, lineCol)
					}
					if e.Style != preview.FlowEdgePlain && len(pts) >= 2 {
						prev := pts[len(pts)-2]
						last := pts[len(pts)-1]
						drawArrowHead(p, prev[0], prev[1], last[0], last[1], lineCol)
					}
					if e.Label != "" {
						lw, lh := p.MeasureText(160, ui.Span{Text: e.Label, Font: macPlanetFont, Size: 11})
						pill := ui.Rect{X: labelX - lw/2 - 6, Y: labelY - lh/2 - 2, W: lw + 12, H: lh + 4}
						p.Fill(pill, labelBg, 4)
						p.Stroke(pill, pal.prefsCardBorder, 4, 0.5)
						p.RichText(labelX-lw/2, labelY-lh/2, lw+2, ui.Span{Text: e.Label, Font: macPlanetFont, Size: 11, Color: pal.secondary})
					}
				}

				// 2. Draw nodes and centered labels.
				for _, n := range d.Nodes {
					r := ui.Rect{X: ox + n.Rect.X, Y: oy + n.Rect.Y, W: n.Rect.W, H: n.Rect.H}
					switch n.Shape {
					case preview.FlowShapeDiamond:
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						var path ui.Path
						path.MoveTo(cx, r.Y)
						path.LineTo(r.X+r.W, cy)
						path.LineTo(cx, r.Y+r.H)
						path.LineTo(r.X, cy)
						path.Close()
						p.FillPath(&path, diamondBg)
						p.StrokePath(&path, 1.0, diamondBorder)
					case preview.FlowShapeCircle:
						rad := r.W / 2
						p.Shadow(r, rad, 0, 1, 4, 0, pal.prefsCardShadow)
						p.Fill(r, nodeBg, rad)
						p.Stroke(r, nodeBorder, rad, 0.75)
					case preview.FlowShapeStadium:
						rad := r.H / 2
						p.Shadow(r, rad, 0, 1, 4, 0, pal.prefsCardShadow)
						p.Fill(r, nodeBg, rad)
						p.Stroke(r, nodeBorder, rad, 0.75)
					default:
						p.Shadow(r, 8, 0, 1, 4, 0, pal.prefsCardShadow)
						p.Fill(r, nodeBg, 8)
						p.Stroke(r, nodeBorder, 8, 0.75)
					}

					label := preview.TruncateFlowLabel(n.Label, 28)
					tw, th := p.MeasureText(r.W-16, ui.Span{Text: label, Font: macPlanetFont, Size: 12.5, Weight: 500})
					tx := r.X + (r.W-tw)/2
					ty := r.Y + (r.H-th)/2
					p.RichText(tx, ty, tw+2, ui.Span{Text: label, Font: macPlanetFont, Size: 12.5, Weight: 500, Color: pal.ink})
				}
			})
		})
	})
}

func drawSolidPolyline(p *ui.Painter, pts [][2]float32, width float32, c ui.Color) {
	if len(pts) < 2 {
		return
	}
	var path ui.Path
	path.MoveTo(pts[0][0], pts[0][1])
	for _, pt := range pts[1:] {
		path.LineTo(pt[0], pt[1])
	}
	p.StrokePath(&path, width, c)
}

func drawDashedPolyline(p *ui.Painter, pts [][2]float32, width float32, c ui.Color) {
	for i := 0; i+1 < len(pts); i++ {
		drawDashedSegment(p, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], width, c)
	}
}

func drawDashedSegment(p *ui.Painter, x0, y0, x1, y1, width float32, c ui.Color) {
	dx, dy := x1-x0, y1-y0
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		return
	}
	ux, uy := dx/dist, dy/dist
	const dash, gap = float32(5), float32(4)
	for pos := float32(0); pos < dist; pos += dash + gap {
		end := min(pos+dash, dist)
		var seg ui.Path
		seg.MoveTo(x0+ux*pos, y0+uy*pos)
		seg.LineTo(x0+ux*end, y0+uy*end)
		p.StrokePath(&seg, width, c)
	}
}

func drawArrowHead(p *ui.Painter, x0, y0, x1, y1 float32, c ui.Color) {
	dx, dy := x1-x0, y1-y0
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		return
	}
	ux, uy := dx/dist, dy/dist
	px, py := -uy, ux
	const arrowLen, arrowHalfW = float32(7.5), float32(4.0)
	bx, by := x1-ux*arrowLen, y1-uy*arrowLen
	var head ui.Path
	head.MoveTo(x1, y1)
	head.LineTo(bx+px*arrowHalfW, by+py*arrowHalfW)
	head.LineTo(bx-px*arrowHalfW, by-py*arrowHalfW)
	head.Close()
	p.FillPath(&head, c)
}
