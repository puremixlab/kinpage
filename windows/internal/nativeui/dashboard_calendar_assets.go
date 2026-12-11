package nativeui

import (
	"bytes"
	"embed"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Embed only the lightweight 365-day quote metadata (~450 KB).
// All calendar illustration style folders live externally on disk so Kinpage.exe
// stays lean and fast to build while supporting all 6 full 365-day art styles.
//
//go:embed assets/calendar/calendar_365.json
var writingDeskCalendarFS embed.FS

type calendarDayEntry struct {
	Date    string `json:"date"`
	Almanac string `json:"almanac"`
	Quote   string `json:"quote"`
	Source  string `json:"source"`
	Creator string `json:"creator"`
	MotifCN string `json:"motif_cn"`
}

type calendarArtStyle struct {
	name  string
	files map[string]string // "MM-DD" -> absolute file path
	keys  []string          // sorted "MM-DD" keys
}

const maxCalendarArtCacheEntries = 24

var (
	calendarDataOnce sync.Once
	calendarEntries  map[string]calendarDayEntry
	calendarOrder    []calendarDayEntry

	calendarArtMu        sync.Mutex
	calendarArtIndexed   bool
	calendarArtRoot      string
	calendarArtStyles    []calendarArtStyle
	calendarArtCache     map[string]*ui.Bitmap
	calendarArtCacheRing []string
)

func loadCalendarData() {
	calendarDataOnce.Do(func() {
		calendarEntries = make(map[string]calendarDayEntry, 365)
		raw, err := writingDeskCalendarFS.ReadFile("assets/calendar/calendar_365.json")
		if err != nil {
			return
		}
		var list []calendarDayEntry
		if err := json.Unmarshal(raw, &list); err != nil {
			return
		}
		calendarOrder = list
		for _, item := range list {
			if item.Date != "" {
				calendarEntries[item.Date] = item
			}
		}
	})
}

func calendarEntryFor(t time.Time) calendarDayEntry {
	loadCalendarData()
	key := t.Format("01-02")
	if entry, ok := calendarEntries[key]; ok {
		return entry
	}
	if key == "02-29" {
		if entry, ok := calendarEntries["02-28"]; ok {
			return entry
		}
	}
	if len(calendarOrder) > 0 {
		return calendarOrder[(t.YearDay()-1)%len(calendarOrder)]
	}
	return calendarDayEntry{
		Date:    key,
		Almanac: "宜灵光闪现",
		Quote:   "写作不需要宏大的开场，只需要一盏安静的灯、一张干净的桌面。",
		Source:  "《写作台笔记》",
		Creator: "每日摘录",
	}
}

func isCalendarImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".webp", ".png", ".jpg", ".jpeg":
		return true
	default:
		return false
	}
}

func scanCalendarImageDir(dir string) (map[string]string, []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	files := make(map[string]string)
	keys := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := filepath.Ext(name)
		if !isCalendarImageExt(ext) {
			continue
		}
		stem := strings.TrimSuffix(name, ext)
		if stem == "" {
			continue
		}
		files[stem] = filepath.Join(dir, name)
		keys = append(keys, stem)
	}
	if len(keys) == 0 {
		return nil, nil
	}
	slices.Sort(keys)
	return files, keys
}

func resolveCalendarImagesRoot() string {
	var candidates []string

	// 1. Explicit environment override (power users & tests).
	for _, envKey := range []string{"KINPAGE_CALENDAR_DIR", "PLANET_CALENDAR_DIR"} {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
			candidates = append(candidates, v)
		}
	}

	// 2. Adjacent to the running executable (installed app bundle).
	if exe, err := os.Executable(); err == nil && exe != "" {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "calendar", "images"),
			filepath.Join(exeDir, "assets", "calendar", "images"),
		)
	}

	// 3. Per-user local data directories.
	if localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localAppData != "" {
		candidates = append(candidates, filepath.Join(localAppData, "Kinpage", "calendar", "images"))
	}
	if appData := strings.TrimSpace(os.Getenv("APPDATA")); appData != "" {
		candidates = append(candidates, filepath.Join(appData, "Planet", "calendar", "images"))
	}

	// 4. Development workspace paths (walking up from CWD so go run & go test both resolve).
	if cwd, err := os.Getwd(); err == nil && cwd != "" {
		dir := cwd
		for range 5 {
			candidates = append(candidates,
				filepath.Join(dir, "internal", "nativeui", "assets", "calendar", "images"),
				filepath.Join(dir, "windows", "internal", "nativeui", "assets", "calendar", "images"),
				filepath.Join(dir, "assets", "calendar", "images"),
			)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return ""
}

func ensureCalendarArtIndexedLocked() {
	if calendarArtIndexed {
		return
	}
	calendarArtIndexed = true
	calendarArtCache = make(map[string]*ui.Bitmap)
	calendarArtCacheRing = nil
	calendarArtStyles = nil

	root := resolveCalendarImagesRoot()
	calendarArtRoot = root
	if root == "" {
		return
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}

	// Each subdirectory with images is indexed as a distinct art style (sorted by name).
	var subdirs []string
	for _, e := range entries {
		if e.IsDir() {
			subdirs = append(subdirs, e.Name())
		}
	}
	slices.Sort(subdirs)
	for _, sub := range subdirs {
		files, keys := scanCalendarImageDir(filepath.Join(root, sub))
		if len(keys) > 0 {
			calendarArtStyles = append(calendarArtStyles, calendarArtStyle{
				name:  sub,
				files: files,
				keys:  keys,
			})
		}
	}

	// Backward compatibility: if flat images exist directly in root/, include them too.
	if files, keys := scanCalendarImageDir(root); len(keys) > 0 {
		calendarArtStyles = append([]calendarArtStyle{{
			name:  "default",
			files: files,
			keys:  keys,
		}}, calendarArtStyles...)
	}
}

func resetCalendarArtIndexForTest() {
	calendarArtMu.Lock()
	calendarArtIndexed = false
	calendarArtRoot = ""
	calendarArtStyles = nil
	calendarArtCache = nil
	calendarArtCacheRing = nil
	calendarArtMu.Unlock()
}

func calendarStyleCount() int {
	calendarArtMu.Lock()
	defer calendarArtMu.Unlock()
	ensureCalendarArtIndexedLocked()
	return len(calendarArtStyles)
}

func calendarStyleNames() []string {
	calendarArtMu.Lock()
	defer calendarArtMu.Unlock()
	ensureCalendarArtIndexedLocked()
	names := make([]string, len(calendarArtStyles))
	for i, s := range calendarArtStyles {
		names[i] = s.name
	}
	return names
}

func calendarArtworkFor(t time.Time) *ui.Bitmap {
	return calendarArtworkForStyle(t, 0)
}

// calendarArtworkForStyle loads and decodes the external watercolor bitmap for
// date t and art style styleIdx. Returns nil gracefully if no external calendar
// directory is present.
func calendarArtworkForStyle(t time.Time, styleIdx int) *ui.Bitmap {
	calendarArtMu.Lock()
	ensureCalendarArtIndexedLocked()
	if len(calendarArtStyles) == 0 {
		calendarArtMu.Unlock()
		return nil
	}
	idx := styleIdx % len(calendarArtStyles)
	if idx < 0 {
		idx += len(calendarArtStyles)
	}
	style := calendarArtStyles[idx]

	key := t.Format("01-02")
	filePath, ok := style.files[key]
	if !ok && key == "02-29" {
		filePath, ok = style.files["02-28"]
		if ok {
			key = "02-28"
		}
	}
	if !ok {
		fallbackIdx := (t.YearDay() - 1) % len(style.keys)
		if fallbackIdx < 0 {
			fallbackIdx = 0
		}
		key = style.keys[fallbackIdx]
		filePath = style.files[key]
	}

	cacheKey := style.name + "/" + key
	if bmp, cached := calendarArtCache[cacheKey]; cached {
		calendarArtMu.Unlock()
		return bmp
	}
	calendarArtMu.Unlock()

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}
	bmp := decodeWatercolorBitmap(raw, 560)
	if bmp == nil {
		return nil
	}

	calendarArtMu.Lock()
	if calendarArtCache == nil {
		calendarArtCache = make(map[string]*ui.Bitmap)
	}
	if _, exists := calendarArtCache[cacheKey]; !exists {
		if len(calendarArtCacheRing) >= maxCalendarArtCacheEntries {
			evict := calendarArtCacheRing[0]
			calendarArtCacheRing = calendarArtCacheRing[1:]
			delete(calendarArtCache, evict)
		}
		calendarArtCacheRing = append(calendarArtCacheRing, cacheKey)
	}
	calendarArtCache[cacheKey] = bmp
	calendarArtMu.Unlock()
	return bmp
}

// decodeWatercolorBitmap decodes a WebP/PNG/JPG illustration, knocks out the
// outer pure-white paper backdrop via border-seeded flood fill with soft edge
// feathering (keeping interior whites like snow, moon, and paper pages opaque),
// crops excessive empty margins, and scales down to maxDim.
func decodeWatercolorBitmap(raw []byte, maxDim int) *ui.Bitmap {
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}

	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), src, b.Min, draw.Src)

	knockOutOuterWhite(nrgba)
	cropped := cropTightWithMargin(nrgba, 0.04)
	scaled := scaleImageToMaxDim(cropped, maxDim)
	return ui.NewBitmap(scaled)
}

func isNearWhitePaper(r, g, b uint8) bool {
	minC := min(r, min(g, b))
	maxC := max(r, max(g, b))
	return minC >= 234 && (maxC-minC) <= 20
}

func knockOutOuterWhite(img *image.NRGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w <= 2 || h <= 2 {
		return
	}
	bg := make([]bool, w*h)
	queue := make([]int, 0, (w+h)*2)

	enqueue := func(x, y int) {
		idx := y*w + x
		if bg[idx] {
			return
		}
		p := img.NRGBAAt(x, y)
		if p.A < 16 || isNearWhitePaper(p.R, p.G, p.B) {
			bg[idx] = true
			queue = append(queue, idx)
		}
	}

	for x := range w {
		enqueue(x, 0)
		enqueue(x, h-1)
	}
	for y := range h {
		enqueue(0, y)
		enqueue(w-1, y)
	}

	for head := 0; head < len(queue); head++ {
		idx := queue[head]
		x, y := idx%w, idx/w
		if x > 0 {
			enqueue(x-1, y)
		}
		if x+1 < w {
			enqueue(x+1, y)
		}
		if y > 0 {
			enqueue(x, y-1)
		}
		if y+1 < h {
			enqueue(x, y+1)
		}
	}

	// Clear flood-filled outer paper pixels to transparent.
	for i, isBG := range bg {
		if isBG {
			img.Pix[i*4+3] = 0
		}
	}

	// Softly feather a 4-pixel fringe adjacent to the outer background so
	// translucent watercolor washes melt seamlessly into both light & dark canvas.
	fringe := make([]uint8, w*h)
	for ring := uint8(1); ring <= 4; ring++ {
		for y := 1; y < h-1; y++ {
			for x := 1; x < w-1; x++ {
				idx := y*w + x
				if bg[idx] || fringe[idx] != 0 {
					continue
				}
				if ring == 1 {
					if bg[idx-1] || bg[idx+1] || bg[idx-w] || bg[idx+w] {
						fringe[idx] = 1
					}
				} else {
					prev := ring - 1
					if fringe[idx-1] == prev || fringe[idx+1] == prev || fringe[idx-w] == prev || fringe[idx+w] == prev {
						fringe[idx] = ring
					}
				}
			}
		}
	}

	for i, ring := range fringe {
		if ring == 0 {
			continue
		}
		off := i * 4
		r, g, bl, a := img.Pix[off], img.Pix[off+1], img.Pix[off+2], img.Pix[off+3]
		if a == 0 {
			continue
		}
		lum := (int(r)*299 + int(g)*587 + int(bl)*114) / 1000
		if lum <= 198 {
			continue
		}
		// Scale alpha smoothly as pixel approaches paper white.
		t := float32(246-lum) / float32(246-198)
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		floor := float32(ring-1) * 0.22
		t = floor + (1-floor)*t
		img.Pix[off+3] = clampByte(float32(a) * t)
	}
}

func cropTightWithMargin(img *image.NRGBA, marginFrac float32) *image.NRGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := range h {
		for x := range w {
			if img.Pix[(y*w+x)*4+3] > 12 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		return img
	}
	padX := int(float32(maxX-minX+1) * marginFrac)
	padY := int(float32(maxY-minY+1) * marginFrac)
	minX = max(0, minX-padX)
	minY = max(0, minY-padY)
	maxX = min(w-1, maxX+padX)
	maxY = min(h-1, maxY+padY)

	cw, ch := maxX-minX+1, maxY-minY+1
	dst := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	draw.Draw(dst, dst.Bounds(), img, image.Pt(minX, minY), draw.Src)
	return dst
}

func scaleImageToMaxDim(img *image.NRGBA, maxDim int) *image.NRGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if maxDim <= 0 || (w <= maxDim && h <= maxDim) {
		return img
	}
	var nw, nh int
	if w >= h {
		nw = maxDim
		nh = max(1, h*maxDim/w)
	} else {
		nh = maxDim
		nw = max(1, w*maxDim/h)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
	return dst
}
