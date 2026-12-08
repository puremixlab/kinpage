// Package publisher builds and publishes a snapshot using a Kubo node.
package publisher

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"windows/internal/attachments"
	"windows/internal/buildcache"
	"windows/internal/sitegen"
	"windows/internal/store"
)

type DeploymentResult struct {
	Target string `json:"target"`
	URL    string `json:"url,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Node interface {
	EnsureKey(string) (string, error)
	LookupKey(string) (string, error)
	Add(string) (string, error)
	PublishOnline(string, string) (string, error)
}

type Result struct {
	CID              string             `json:"cid"`
	IPNS             string             `json:"ipns"`
	Revision         uint64             `json:"revision"`
	Pending          bool               `json:"pending"`
	PinnableWarning  string             `json:"pinnableWarning,omitempty"`
	TelegramWarning  string             `json:"telegramWarning,omitempty"`
	KinpinURL        string             `json:"kinpinUrl,omitempty"`
	KinpinStatus     string             `json:"kinpinStatus,omitempty"`
	KinpinHasCurrent bool               `json:"kinpinHasCurrent,omitempty"`
	Deployments      []DeploymentResult `json:"deployments,omitempty"`
	ArticlePath      string             `json:"-"`
	KinpinConfigured bool               `json:"-"`
}

func (r Result) HasWarnings() bool {
	return r.PinnableWarning != "" || r.TelegramWarning != "" ||
		slices.ContainsFunc(r.Deployments, func(item DeploymentResult) bool { return item.Error != "" })
}
func Publish(node Node, tempParent string, site store.Site, articles []store.Article) (Result, error) {
	return PublishWithTemplate(node, tempParent, site, articles, "")
}

func PublishWithTemplate(node Node, tempParent string, site store.Site, articles []store.Article, templateDir string) (Result, error) {
	return PublishWithAssets(node, tempParent, site, articles, templateDir, "")
}

func PublishWithAssets(node Node, tempParent string, site store.Site, articles []store.Article, templateDir, attachmentRoot string) (Result, error) {
	dir, err := os.MkdirTemp(tempParent, "planet-publish-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)
	if err = StagePublicSite(dir, site, articles, templateDir, attachmentRoot); err != nil {
		return Result{}, err
	}
	return PublishDirectory(node, dir, site)
}

// StagePublicSite prepares the same public snapshot for every publishing target.
func StagePublicSite(dir string, site store.Site, articles []store.Article, templateDir, attachmentRoot string) error {
	return StagePublicSiteCached(dir, site, articles, templateDir, attachmentRoot, nil)
}

func StagePublicSiteCached(dir string, site store.Site, articles []store.Article, templateDir, attachmentRoot string, cache *buildcache.Cache) error {
	var err error
	if attachmentRoot != "" {
		articles, err = attachments.EnrichPublicationMedia(attachmentRoot, site, articles, cache)
		if err != nil {
			return fmt.Errorf("读取媒体附件失败：%w", err)
		}
	}
	err = sitegen.RenderPublication(dir, site, articles, templateDir, cache)
	if err != nil {
		return fmt.Errorf("生成网站失败：%w", err)
	}
	if attachmentRoot != "" {
		if err := attachments.CopyToPublication(attachmentRoot, dir, articles, cache); err != nil {
			return fmt.Errorf("复制附件失败：%w", err)
		}
		needGrid := needsGridThumbnails(site.TemplateName, templateDir)
		if err := stageThumbnails(attachmentRoot, dir, site, articles, needGrid, cache); err != nil {
			return fmt.Errorf("生成缩略图失败：%w", err)
		}
	} else {
		for _, article := range articles {
			if len(article.Attachments) > 0 {
				return fmt.Errorf("附件存储位置未设置")
			}
		}
	}
	if err := sitegen.WritePublicationAliases(dir, articles); err != nil {
		return fmt.Errorf("生成文章自定义路径失败：%w", err)
	}
	return nil
}

func stageThumbnails(root, dir string, site store.Site, articles []store.Article, grid bool, cache *buildcache.Cache) error {
	// Rendering validated identifiers, but older imports can contain duplicate
	// article identifiers. Keep each output directory single-writer.
	jobs := make(chan store.Article, len(articles))
	seen := make(map[string]bool)
	for _, article := range articles {
		if article.VideoFilename == "" && !grid {
			continue
		}
		key := strings.ToLower(article.ID)
		if seen[key] {
			for _, article := range articles {
				if err := attachments.GeneratePublicationThumbnails(root, site, article, dir, grid, nil); err != nil {
					return err
				}
			}
			return nil
		}
		seen[key] = true
		jobs <- article
	}
	close(jobs)
	var wg sync.WaitGroup
	var first sync.Once
	var result error
	for range min(4, len(jobs)) {
		wg.Go(func() {
			for article := range jobs {
				if err := attachments.GeneratePublicationThumbnails(root, site, article, dir, grid, cache); err != nil {
					first.Do(func() { result = err })
					return
				}
			}
		})
	}
	wg.Wait()
	return result
}

// PublishDirectory publishes an already prepared public website after verifying its identity.
func PublishDirectory(node Node, dir string, site store.Site) (Result, error) {
	var err error
	var key string
	if site.IPNS != "" {
		key, err = node.LookupKey(site.ID)
		if err == nil && key != site.IPNS {
			return Result{}, fmt.Errorf("站点密钥缺失或与原 IPNS 身份不匹配")
		}
	} else {
		key, err = node.EnsureKey(site.ID)
	}
	if err != nil {
		return Result{}, fmt.Errorf("无法读取站点密钥：%w", err)
	}
	cid, err := node.Add(dir)
	if err != nil {
		return Result{}, fmt.Errorf("添加网站到 IPFS 失败：%w", err)
	}
	name, err := node.PublishOnline(site.ID, cid)
	if err != nil {
		return Result{}, fmt.Errorf("IPNS 发布失败：%w", err)
	}
	if name != key {
		return Result{}, fmt.Errorf("发布的 IPNS 名称与站点密钥不匹配")
	}
	return Result{CID: cid, IPNS: name}, nil
}

func needsGridThumbnails(templateName, templateDir string) bool {
	if templateDir != "" {
		if b, err := os.ReadFile(filepath.Join(templateDir, "template.json")); err == nil {
			var meta struct {
				Name string `json:"name"`
			}
			if json.Unmarshal(b, &meta) == nil && meta.Name != "" {
				templateName = meta.Name
			}
		}
	}
	return templateName == "Grid" || templateName == "Sepia"
}
