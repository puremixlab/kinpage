package attachments

import (
	"image"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"

	_ "golang.org/x/image/webp"
	"windows/internal/buildcache"
	"windows/internal/store"
)

const gridThumbMaxSize = 512

func GeneratePublicationThumbnails(root string, site store.Site, article store.Article, dir string, grid bool, cache *buildcache.Cache) error {
	out := filepath.Join(dir, article.ID)
	poster := filepath.Join(out, "_videoThumbnail.png")
	videoKey := ""
	if _, err := os.Lstat(poster); os.IsNotExist(err) && validName(article.VideoFilename) {
		video := filepath.Join(out, article.VideoFilename)
		videoKey = cache.FileKey("video-poster"+filepath.Ext(video), video)
	}
	if videoKey == "" || !cache.Restore(videoKey, poster) {
		if err := generateVideoThumbnail(root, site, article, dir, videoKey != ""); err != nil {
			return err
		}
		if videoKey != "" {
			cache.Remember(videoKey, poster)
		}
	}
	if !grid {
		return nil
	}
	hero := article.HeroImage
	if hero == "" {
		hero = store.DeriveHeroImage(article.Content, article.Attachments)
	}
	heroKey := ""
	if validName(hero) {
		heroKey = cache.FileKey("grid-hero", filepath.Join(out, hero))
	}
	posterKey := cache.FileKey("grid-poster", poster)
	if heroKey == "" && posterKey == "" {
		return GenerateGridThumbnails(root, site, article, dir)
	}
	key := cache.Key("grid-512", heroKey, posterKey)
	jpg, png := filepath.Join(out, "_grid.jpg"), filepath.Join(out, "_grid.png")
	jpgKey, pngKey := cache.Key(key, "jpeg"), cache.Key(key, "png")
	hasJPEG, hasPNG := cache.Restore(jpgKey, jpg), cache.Restore(pngKey, png)
	if hasJPEG && hasPNG {
		return nil
	}
	if hasJPEG {
		if err := os.Remove(jpg); err != nil {
			return err
		}
	}
	if hasPNG {
		if err := os.Remove(png); err != nil {
			return err
		}
	}
	if err := generateGridThumbnails(root, site, article, dir, true); err != nil {
		return err
	}
	cache.Remember(jpgKey, jpg)
	cache.Remember(pngKey, png)
	return nil
}

// GenerateGridThumbnails creates center-cropped square _grid.jpg and _grid.png
// derivative thumbnails for Grid/Sepia gallery templates from the article's
// HeroImage (or generated _videoThumbnail.png). These files are written only
// into the rendered site output directory and are never added to attachments.
func GenerateGridThumbnails(root string, site store.Site, article store.Article, destSiteDir string) error {
	return generateGridThumbnails(root, site, article, destSiteDir, false)
}

func generateGridThumbnails(root string, site store.Site, article store.Article, destSiteDir string, staged bool) error {
	var src image.Image
	articleOutDir := filepath.Join(destSiteDir, article.ID)
	hero := article.HeroImage
	if hero == "" {
		hero = store.DeriveHeroImage(article.Content, article.Attachments)
	}
	if hero != "" && validName(hero) {
		var f *os.File
		var err error
		if staged && slices.Contains(article.Attachments, hero) {
			f, err = os.Open(filepath.Join(articleOutDir, hero))
		} else {
			f, err = OpenRegistered(root, site, article, hero)
		}
		if err == nil {
			img, _, decErr := image.Decode(f)
			_ = f.Close()
			if decErr == nil {
				src = img
			}
		}
	}
	if src == nil {
		vtPath := filepath.Join(articleOutDir, "_videoThumbnail.png")
		if f, err := os.Open(vtPath); err == nil {
			img, _, decErr := image.Decode(f)
			_ = f.Close()
			if decErr == nil {
				src = img
			}
		}
	}
	if src == nil {
		return nil
	}

	square := centerCropAndScaleSquare(src, gridThumbMaxSize)
	if err := os.MkdirAll(articleOutDir, 0700); err != nil {
		return err
	}

	if err := writeGridThumbnail(filepath.Join(articleOutDir, "_grid.jpg"), func(out io.Writer) error {
		return jpeg.Encode(out, square, &jpeg.Options{Quality: 85})
	}); err != nil {
		return err
	}
	return writeGridThumbnail(filepath.Join(articleOutDir, "_grid.png"), func(out io.Writer) error { return png.Encode(out, square) })
}

func writeGridThumbnail(path string, encode func(io.Writer) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".grid-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := encode(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func centerCropAndScaleSquare(src image.Image, maxSize int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := w
	if h < side {
		side = h
	}
	if side <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	x0 := b.Min.X + (w-side)/2
	y0 := b.Min.Y + (h-side)/2

	outSize := side
	if outSize > maxSize {
		outSize = maxSize
	}
	dst := image.NewRGBA(image.Rect(0, 0, outSize, outSize))
	if outSize == side {
		draw.Draw(dst, dst.Bounds(), src, image.Pt(x0, y0), draw.Src)
		return dst
	}
	// Keep the same nearest-neighbor coordinates for the packed-pixel cases.
	copyPixel := func(dx, dy, sx, sy int) { dst.Set(dx, dy, src.At(sx, sy)) }
	switch image := src.(type) {
	case *image.RGBA:
		copyPixel = func(dx, dy, sx, sy int) {
			to, from := dst.PixOffset(dx, dy), image.PixOffset(sx, sy)
			copy(dst.Pix[to:to+4], image.Pix[from:from+4])
		}
	case *image.NRGBA:
		copyPixel = func(dx, dy, sx, sy int) {
			to, from := dst.PixOffset(dx, dy), image.PixOffset(sx, sy)
			pixel := image.Pix[from : from+4]
			a := uint32(pixel[3])
			for i := range 3 {
				dst.Pix[to+i] = uint8(uint32(pixel[i]) * 0x101 * a / 0xff >> 8)
			}
			dst.Pix[to+3] = pixel[3]
		}
	}
	for dy := 0; dy < outSize; dy++ {
		sy := y0 + (dy*side)/outSize
		for dx := 0; dx < outSize; dx++ {
			sx := x0 + (dx*side)/outSize
			copyPixel(dx, dy, sx, sy)
		}
	}
	return dst
}
