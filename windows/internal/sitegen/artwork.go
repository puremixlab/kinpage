package sitegen

import (
	"os"
	"path/filepath"

	"windows/internal/buildcache"
	"windows/internal/siteimage"
)

func writeSiteArtwork(dir, avatar string, cache *buildcache.Cache) error {
	if avatar == "" || cache == nil {
		return siteimage.WriteFiles(dir, avatar)
	}
	base := cache.Key("site-artwork", avatar)
	avatarPath, iconPath := filepath.Join(dir, "avatar.png"), filepath.Join(dir, "favicon.ico")
	avatarKey, iconKey := cache.Key(base, "avatar"), cache.Key(base, "favicon")
	if cache.Restore(avatarKey, avatarPath) {
		if cache.Restore(iconKey, iconPath) {
			return nil
		}
		// Regeneration must never truncate a file still linked from the cache.
		if err := os.Remove(avatarPath); err != nil {
			return err
		}
	}
	if err := siteimage.WriteFiles(dir, avatar); err != nil {
		return err
	}
	cache.Remember(avatarKey, avatarPath)
	cache.Remember(iconKey, iconPath)
	return nil
}
