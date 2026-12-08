// Package follow reads Planet sites through Kubo without a public HTTP gateway.
package follow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	ensip15 "github.com/adraffy/go-ens-normalize/ensip15"

	"windows/internal/backup"
	"windows/internal/feeds"
	"windows/internal/preview"
	"windows/internal/siteimage"
)

type Node interface {
	ResolveContext(context.Context, string) (string, error)
	ReadContext(context.Context, string, string) ([]byte, error)
	PinContext(context.Context, string) error
}
type Result struct {
	Feed      feeds.Feed
	CID       string
	Unchanged bool
	LoadIcon  feeds.IconLoader
}

var ipnsName = regexp.MustCompile(`^(?:k51|bafz|Qm|12D3Koo)[A-Za-z0-9]{8,}$`)
var articleID = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

func Normalize(address string) (string, error) {
	name := strings.TrimSpace(address)
	for _, prefix := range []string{"planet://", "ipns://", "/ipns/"} {
		if strings.HasPrefix(strings.ToLower(name), prefix) {
			name = name[len(prefix):]
			break
		}
	}
	name = strings.TrimSuffix(name, "/")
	if ipnsName.MatchString(name) {
		return name, nil
	}
	normalized, err := ensip15.Shared().Normalize(name)
	if err == nil && (strings.HasSuffix(normalized, ".eth") || strings.HasSuffix(normalized, ".bit") || strings.HasSuffix(normalized, ".sol") || strings.HasSuffix(normalized, ".fc")) {
		return normalized, nil
	}
	return "", errors.New("请输入 Planet/IPNS 名称或 .eth / .bit / .sol / .fc 域名")
}
func Fetch(node Node, address string, pin bool) (Result, error) {
	ctx := context.Background()
	result, err := FetchContent(ctx, node, address, pin)
	if err == nil {
		result.Feed.IconPNG = result.LoadIcon(ctx)
		result.LoadIcon = nil
	}
	return result, err
}

func FetchContent(ctx context.Context, node Node, address string, pin bool) (Result, error) {
	return RefreshContent(ctx, node, address, "", pin)
}

func RefreshContent(ctx context.Context, node Node, address, previousPath string, pin bool) (Result, error) {
	name, err := Normalize(address)
	if err != nil {
		return Result{}, err
	}
	resolved, err := node.ResolveContext(ctx, name)
	if err != nil {
		return Result{}, fmt.Errorf("解析站点失败：%w", err)
	}
	parts := strings.SplitN(resolved, "/", 2)
	cid := parts[0]
	basePath := ""
	if !regexp.MustCompile(`^[A-Za-z0-9-]+$`).MatchString(cid) {
		return Result{}, errors.New("站点 CID 无效")
	}
	if len(parts) > 1 {
		basePath = parts[1]
		for _, part := range strings.Split(basePath, "/") {
			if !backup.SafeName(part) {
				return Result{}, errors.New("站点子路径无效")
			}
		}
	}
	if resolved == previousPath {
		return Result{CID: cid, Unchanged: true}, ctx.Err()
	}
	metadataPath := "planet.json"
	if basePath != "" {
		metadataPath = basePath + "/" + metadataPath
	}
	raw, err := node.ReadContext(ctx, cid, metadataPath)
	if err != nil {
		return Result{}, fmt.Errorf("读取站点失败：%w", err)
	}
	var planet struct {
		Name     string `json:"name"`
		About    string `json:"about"`
		Articles []struct {
			ID            string   `json:"id"`
			Link          string   `json:"link"`
			Title         string   `json:"title"`
			Content       string   `json:"content"`
			Rendered      string   `json:"contentRendered"`
			Created       *float64 `json:"created"`
			Attachments   []string `json:"attachments"`
			AudioFilename string   `json:"audioFilename"`
		} `json:"articles"`
	}
	if err = json.Unmarshal(raw, &planet); err != nil || planet.Name == "" || planet.Articles == nil || len(planet.Articles) > 100000 {
		return Result{}, errors.New("Planet 公开元数据无效")
	}
	base := &url.URL{Scheme: "https", Host: "ipfs.io", Path: "/ipns/" + name + "/"}
	feed := feeds.Feed{Title: planet.Name, Description: planet.About, Link: base.String(), Items: []feeds.Item{}, ResolvedIPFSPath: resolved}
	for _, a := range planet.Articles {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		if !articleID.MatchString(a.ID) || len(a.ID) > 128 {
			return Result{}, errors.New("文章标识无效")
		}
		for _, name := range a.Attachments {
			if !backup.SafeName(name) || strings.HasSuffix(strings.ToLower(name), ".key") {
				return Result{}, errors.New("附件名称无效")
			}
		}
		if a.AudioFilename != "" {
			found := false
			for _, n := range a.Attachments {
				if n == a.AudioFilename {
					found = true
					break
				}
			}
			if !found {
				return Result{}, errors.New("音频附件未登记")
			}
		}
		link := a.Link
		if link == "" {
			link = "/" + a.ID + "/"
		}
		u, e := url.Parse(link)
		if e != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(u.Path, "/") || u.RawQuery != "" || u.Fragment != "" || strings.Contains(u.Path, `\`) {
			return Result{}, errors.New("文章路径无效")
		}
		for _, segment := range strings.Split(u.Path, "/") {
			if segment == ".." || segment == "." {
				return Result{}, errors.New("文章路径无效")
			}
		}
		ref := &url.URL{Scheme: "https", Host: "ipfs.io", Path: "/ipns/" + name + u.Path}
		content := a.Rendered
		if content == "" {
			content, e = preview.Markdown(a.Content)
			if e != nil {
				return Result{}, e
			}
		}
		date := ""
		if a.Created != nil && *a.Created > -62135596800 && *a.Created < 242640921599 {
			date = time.Unix(int64(*a.Created)+978307200, 0).UTC().Format(time.RFC3339)
		}
		feed.Items = append(feed.Items, feeds.Item{ID: a.ID, Title: a.Title, Link: ref.String(), Content: content, Published: date, ContentCID: cid, ContentPath: basePath, ArticleID: a.ID, Attachments: a.Attachments, AudioFilename: a.AudioFilename})
	}
	if pin {
		if err = node.PinContext(ctx, cid); err != nil {
			return Result{}, fmt.Errorf("固定站点失败：%w", err)
		}
	}
	return Result{Feed: feed, CID: cid, LoadIcon: func(ctx context.Context) string {
		return readPlanetIcon(ctx, node, cid, basePath)
	}}, ctx.Err()
}

func readPlanetIcon(ctx context.Context, node Node, cid, basePath string) string {
	for _, filename := range []string{"avatar.png", "favicon.ico"} {
		if ctx.Err() != nil {
			return ""
		}
		iconPath := filename
		if basePath != "" {
			iconPath = basePath + "/" + filename
		}
		candidateCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		raw, err := node.ReadContext(candidateCtx, cid, iconPath)
		cancel()
		if err != nil || len(raw) == 0 {
			continue
		}
		if encoded, err := siteimage.NormalizeIcon(raw); err == nil && encoded != "" {
			return encoded
		}
	}
	return ""
}
