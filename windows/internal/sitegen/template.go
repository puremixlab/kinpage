package sitegen

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"windows/internal/backup"
	"windows/internal/buildcache"
	"windows/internal/services"
	"windows/internal/store"
	"windows/internal/templatecatalog"
	"windows/internal/templates"
)

// Original templates apply a JavaScript escape filter inside HTML attributes.
// Correct only the known social hrefs after rendering; the values are validated.
func renderSiteTemplate(renderer *templates.Renderer, name string, ctx map[string]any, site store.Site) (string, error) {
	page, err := renderer.Render(name, ctx)
	if err != nil {
		return "", err
	}
	escapeJS := func(value string) string {
		var b strings.Builder
		for _, r := range value {
			if r < 32 || strings.ContainsRune(`\\'\"<>&=-;`, r) || r == '\u2028' || r == '\u2029' {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	for _, entry := range []struct{ prefix, value string }{{"https://twitter.com/", site.TwitterUsername}, {"https://github.com/", site.GithubUsername}, {"https://t.me/", site.TelegramUsername}, {"", site.DiscordLink}} {
		if entry.value == "" {
			continue
		}
		old := `href="` + entry.prefix + escapeJS(entry.value) + `"`
		fresh := `href="` + html.EscapeString(entry.prefix+entry.value) + `"`
		page = strings.ReplaceAll(page, old, fresh)
	}
	var missing strings.Builder
	for _, link := range socialLinks(site) {
		href := html.EscapeString(link.Href)
		if !strings.Contains(page, `href="`+href+`"`) {
			missing.WriteString(`<a href="` + href + `" target="_blank" rel="noopener noreferrer">` + html.EscapeString(link.Title) + `</a> `)
		}
	}
	if missing.Len() > 0 {
		if pos := strings.LastIndex(strings.ToLower(page), "</body>"); pos >= 0 {
			extra := `<nav class="planet-social-extra" aria-label="Social links">` + missing.String() + `</nav>`
			page = page[:pos] + extra + page[pos:]
		}
	}
	if bodyStart := string(customCodeBodyStart(site)); bodyStart != "" && !strings.Contains(page, bodyStart) {
		if pos := strings.Index(strings.ToLower(page), "<body>"); pos >= 0 {
			insert := pos + len("<body>")
			page = page[:insert] + bodyStart + page[insert:]
		}
	}
	if bodyEnd := string(customCodeBodyEnd(site)); bodyEnd != "" && !strings.Contains(page, bodyEnd) {
		if pos := strings.LastIndex(strings.ToLower(page), "</body>"); pos >= 0 {
			page = page[:pos] + bodyEnd + page[pos:]
		}
	}
	return page, nil
}

// RenderWithTemplate implements the index, article and archive subset of Planet templates.
func RenderWithTemplate(dir string, site store.Site, articles []store.Article, templateDir string) error {
	return RenderWithTemplateSettings(dir, site, articles, templateDir, site.TemplateSettings)
}

func RenderWithTemplateSettings(dir string, site store.Site, articles []store.Article, templateDir string, settings map[string]string) error {
	return renderWithTemplateSettings(dir, site, articles, templateDir, settings, "", false, nil)
}

// RenderWithTemplateSettingsForOwnership supplies a private comparison marker;
// its output is evidence only and must never be published.
func RenderWithTemplateSettingsForOwnership(dir string, site store.Site, articles []store.Article, templateDir string, settings map[string]string, marker string) error {
	return renderWithTemplateSettings(dir, site, articles, templateDir, settings, marker, false, nil)
}

func renderWithTemplateSettings(dir string, site store.Site, articles []store.Article, templateDir string, settings map[string]string, buildTimestamp string, indexOnly bool, cache *buildcache.Cache) error {
	site = store.ApplyPlausibleOverride(site)
	var err error
	if !site.Imported {
		site, err = normalizedSiteProfile(site)
		if err != nil {
			return err
		}
	}
	site, err = prepareTags(site, articles)
	if err != nil {
		return err
	}
	var metadata struct {
		Name       string `json:"name"`
		Ideal      int    `json:"idealItemsPerPage"`
		Pagination bool   `json:"generateIndexPagination"`
		Archive    bool   `json:"generateArchive"`
		Tags       bool   `json:"generateTagPages"`
	}
	b, err := os.ReadFile(filepath.Join(templateDir, "template.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &metadata); err != nil || metadata.Name == "" {
		return errors.New("模板信息无效")
	}
	isKinpage := templatecatalog.IsKinpage(metadata.Name)
	seenTags := map[string]string{}
	for _, tags := range append([]map[string]string{site.Tags}, articleTagMaps(articles)...) {
		for key, label := range tags {
			if !backup.ValidTag(key, label) {
				return errors.New("标签名称或路径无效")
			}
			folded := backup.TagFoldKey(key)
			if old, ok := seenTags[folded]; ok && old != key {
				return errors.New("标签路径存在大小写冲突")
			}
			seenTags[folded] = key
		}
	}
	userSettings, err := settingsContext(metadata.Name, settings)
	if err != nil {
		return err
	}
	templatesDir := filepath.Join(templateDir, "templates")
	replaced := replacedPages{indexAndPosts: true}
	if metadata.Tags && !indexOnly {
		replaced.tags = make(map[string]bool)
		for _, article := range articles {
			if article.ArticleType != 1 {
				for key := range article.Tags {
					replaced.tags[key] = true
				}
			}
		}
		if info, err := os.Lstat(filepath.Join(templatesDir, "tags.html")); err == nil {
			if !info.Mode().IsRegular() {
				return errors.New("模板标签索引无效")
			}
			replaced.tagIndex = true
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	renderedMarkdown := make(map[string]string)
	markdown := publicationMarkdown(cache)
	renderMarkdown := func(text string) (string, error) {
		if rendered, ok := renderedMarkdown[text]; ok {
			return rendered, nil
		}
		rendered, err := markdown(text)
		if err == nil {
			renderedMarkdown[text] = rendered
		}
		return rendered, err
	}
	if indexOnly {
		if err := validateRenderableArticles(site, articles); err != nil {
			return err
		}
		if _, err := validatePlausible(site); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	} else if err := renderSite(dir, site, articles, replaced, renderMarkdown, cache); err != nil {
		return err
	}
	if metadata.Name == "Sepia" {
		if !indexOnly {
			b, err := json.MarshalIndent(userSettings, "", "  ")
			if err != nil {
				return err
			}
			if err := cache.Write(filepath.Join(dir, "templateSettings.json"), append(b, '\n')); err != nil {
				return err
			}
		}
		userSettings["highlightColorFilter"] = "url(#planet-highlight-filter)"
		userSettings["foregroundSecondaryColorFilter"] = "url(#planet-secondary-filter)"
	}
	if err := stageTemplateAssets(dir, templateDir, indexOnly, cache); err != nil {
		return err
	}
	cssHash := ""
	if css, err := os.ReadFile(filepath.Join(dir, "assets", "style.css")); err == nil {
		hash := sha256.Sum256(css)
		cssHash = hex.EncodeToString(hash[:])
	}
	planetTags := escapedTags(site.Tags)
	if metadata.Name == "Platinum" {
		// This pinned template explicitly escapes tag labels itself.
		planetTags = site.Tags
	}
	planet := map[string]any{"id": site.ID, "name": site.Name, "about": site.About, "slug": site.Slug, "authorName": site.AuthorName, "domain": site.Domain, "twitterUsername": site.TwitterUsername, "githubUsername": site.GithubUsername, "telegramUsername": site.TelegramUsername, "mastodonUsername": site.MastodonUsername, "discordLink": site.DiscordLink, "podcastLanguage": site.PodcastLanguage, "podcastExplicit": site.PodcastExplicit, "podcastCategories": podcastCategoryMap(site.PodcastCategories), "ipns": site.IPNS, "created": site.Created, "tags": planetTags, "plausibleEnabled": site.PlausibleEnabled, "plausibleDomain": site.PlausibleDomain, "plausibleAPIServer": site.PlausibleAPIServer, "acceptsDonation": site.AcceptsDonation, "acceptsDonationMessage": site.AcceptsDonationMessage, "acceptsDonationETHAddress": site.AcceptsDonationETHAddress, "juiceboxEnabled": site.JuiceboxEnabled, "juiceboxProjectID": site.JuiceboxProjectID}
	if site.PlausibleScriptID != "" {
		planet["plausibleEnabled"] = false
	}
	items := append([]store.Article{}, articles...)
	sortSiteArticles(items)
	rows := make([]map[string]any, 0, len(items))
	byID := map[string]map[string]any{}
	archive := map[string][]map[string]any{}
	sections := []string{}
	tagArticles := map[string][]map[string]any{}
	for _, a := range items {
		if indexOnly && a.ArticleType == 1 {
			continue
		}
		html, err := renderMarkdown(a.Content)
		if err != nil {
			return err
		}
		var pinnedVal any
		if a.Pinned != nil {
			pinnedVal = *a.Pinned
		}
		var heroVal any
		heroName := a.HeroImage
		if heroName == "" {
			heroName = store.DeriveHeroImage(a.Content, a.Attachments)
		}
		if heroName != "" {
			heroVal = url.PathEscape(heroName)
		}
		row := map[string]any{"id": a.ID, "link": articleLink(a), "title": a.Title, "content": a.Content, "contentRendered": html, "created": a.Created, "createdTimestamp": a.Created.Unix(), "modified": a.Modified, "pinned": pinnedVal, "attachments": a.Attachments, "articleReference": a.ArticleReference, "externalLink": a.ExternalLink, "articleType": a.ArticleType, "slug": a.Slug, "hasVideo": a.VideoFilename != "", "hasAudio": a.AudioFilename != "", "videoFilename": url.PathEscape(a.VideoFilename), "audioFilename": url.PathEscape(a.AudioFilename), "audioDuration": a.AudioDuration, "audioByteLength": a.AudioByteLength, "heroImage": heroVal, "tags": escapedTags(a.Tags)}
		if metadata.Name == "Platinum" || metadata.Name == "Sepia" {
			// These pinned templates escape article tag labels explicitly.
			row["tags"] = a.Tags
		}
		if metadata.Name == "Sepia" {
			// Sepia inserts names into a JSON array embedded in an HTML attribute.
			names := make([]string, 0, len(a.Attachments))
			for _, name := range a.Attachments {
				encoded, _ := json.Marshal(url.PathEscape(name))
				names = append(names, htmlEscapeJSON(encoded))
			}
			row["attachments"] = names
		}
		if isKinpage {
			addKinpageArticleFields(row, a, html, heroName)
		}
		byID[a.ID] = row
		if a.ArticleType == 1 {
			continue
		}
		rows = append(rows, row)
		for key := range a.Tags {
			tagArticles[key] = append(tagArticles[key], row)
		}
		if metadata.Archive && !indexOnly {
			month := a.Created.In(time.Local).Format("January 2006")
			if _, ok := archive[month]; !ok {
				sections = append(sections, month)
			}
			archive[month] = append(archive[month], row)
		}
	}
	aboutHTML, err := renderMarkdown(site.About)
	if err != nil {
		return err
	}
	avatar, avatarErr := os.Lstat(filepath.Join(dir, "avatar.png"))
	hasAvatar := avatarErr == nil && avatar.Mode().IsRegular()
	ogImage := ""
	if site.Domain != "" {
		ogImage = store.CanonicalSiteBase(site.Domain, site.IPNS) + "avatar.png"
	} else if site.IPNS != "" {
		ogImage = "https://" + site.IPNS + ".eth.sucks/avatar.png"
	}
	navigation := []map[string]any{}
	for _, n := range navigationItems(items, "") {
		title := n.Title
		if metadata.Name == "Grid" || metadata.Name == "8-bit" {
			title = html.EscapeString(title)
		}
		navigation = append(navigation, map[string]any{"id": n.ID, "title": title, "slug": n.Slug, "externalLink": n.ExternalLink, "weight": n.Weight})
	}
	_, podcastErr := os.Stat(filepath.Join(dir, "podcast.xml"))
	context := map[string]any{"planet": planet, "articles": rows, "assets_prefix": "./", "page_title": site.Name, "page_description": site.About, "page_description_html": aboutHTML, "article_summary": "", "current_item_type": "index", "site_navigation": navigation, "social_links": socialLinks(site), "template_settings": map[string]any{}, "user_settings": userSettings, "og_image_url": ogImage, "style_css_sha256": cssHash, "custom_code_head": string(customCodeHead(site)), "custom_code_body_start": string(customCodeBodyStart(site)), "custom_code_body_end": string(customCodeBodyEnd(site)), "total_pages": 1, "current_page": 1, "has_avatar": hasAvatar, "has_podcast": podcastErr == nil}
	if isKinpage {
		activeTags := make(map[string]string, len(tagArticles))
		for key := range tagArticles {
			activeTags[key] = planetTags[key]
		}
		context["active_tags"] = activeTags
	}
	if buildTimestamp != "" {
		context["build_timestamp"] = buildTimestamp
	}
	renderer, err := templates.NewRenderer(templatesDir)
	if err != nil {
		return fmt.Errorf("打开模板目录失败：%w", err)
	}
	var articlePageBase string
	if cache != nil && !indexOnly && len(items) > 0 {
		sources, stable, err := renderer.StaticSources("blog.html")
		if err != nil {
			return fmt.Errorf("模板文章渲染失败：%w", err)
		}
		if stable {
			inputs := maps.Clone(context)
			usesArticles := false
			for _, source := range sources {
				usesArticles = usesArticles || strings.Contains(source, "articles")
			}
			if !usesArticles {
				delete(inputs, "articles")
			}
			if data, err := json.Marshal(inputs); err == nil {
				sourceJSON, _ := json.Marshal(sources)
				zone, offset := time.Now().Zone()
				articlePageBase = cache.Key("article-template", metadata.Name, string(sourceJSON), string(data),
					site.PlausibleScriptID, site.PlausibleAPIServer, fmt.Sprint(site.PlausibleEnabled), zone, fmt.Sprint(offset))
			}
		}
	}
	perPage := len(rows)
	if metadata.Pagination && metadata.Ideal > 0 {
		perPage = metadata.Ideal
	}
	if perPage == 0 {
		perPage = 1
	}
	totalPages := (len(rows) + perPage - 1) / perPage
	if totalPages == 0 {
		totalPages = 1
	}
	for page := 1; page <= totalPages; page++ {
		ctx := map[string]any{}
		for k, v := range context {
			ctx[k] = v
		}
		start := (page - 1) * perPage
		end := start + perPage
		if end > len(rows) {
			end = len(rows)
		}
		ctx["articles"] = rows[start:end]
		ctx["current_page"] = page
		ctx["total_pages"] = totalPages
		if page > 1 {
			ctx["previous_page"] = fmt.Sprintf("page%d.html", page-1)
		}
		if page < totalPages {
			ctx["next_page"] = fmt.Sprintf("page%d.html", page+1)
		}
		index, err := renderSiteTemplate(renderer, "index.html", ctx, site)
		if err != nil {
			return fmt.Errorf("模板首页渲染失败：%w", err)
		}
		if metadata.Name == "Sepia" {
			index = sepiaIconFilters(index, userSettings)
		}
		index, err = withPlausibleScript(index, site)
		if err != nil {
			return err
		}
		if err = cache.Write(filepath.Join(dir, fmt.Sprintf("page%d.html", page)), []byte(index)); err != nil {
			return err
		}
		if page == 1 {
			if err = cache.Write(filepath.Join(dir, "index.html"), []byte(index)); err != nil {
				return err
			}
		}
	}
	if indexOnly {
		return nil
	}
	renderArticle := func(a store.Article) (string, error) {
		ctx := map[string]any{}
		for k, v := range context {
			ctx[k] = v
		}
		ctx["assets_prefix"] = "../"
		ctx["page_title"] = a.Title
		ctx["current_item_type"] = "article"
		if metadata.Name == "Sepia" {
			ctx["current_item_type"] = "blog"
		}
		ctx["article"] = byID[a.ID]
		ctx["article_id"] = a.ID
		ctx["article_type"] = a.ArticleType
		ctx["content_html"] = byID[a.ID]["contentRendered"]
		ctx["social_image_url"] = ogImage
		if site.IPNS != "" || site.Domain != "" {
			for _, name := range a.Attachments {
				switch strings.ToLower(filepath.Ext(name)) {
				case ".avif", ".jpeg", ".jpg", ".png", ".webp", ".gif", ".tiff", ".heic":
					base := "https://" + site.IPNS + ".eth.sucks/"
					if site.Domain != "" {
						base = store.CanonicalSiteBase(site.Domain, site.IPNS)
					}
					ctx["social_image_url"] = base + url.PathEscape(a.ID) + "/" + url.PathEscape(name)
				}
				if ctx["social_image_url"] != ogImage {
					break
				}
			}
		}
		page, err := renderSiteTemplate(renderer, "blog.html", ctx, site)
		if err != nil {
			return "", fmt.Errorf("模板文章渲染失败：%w", err)
		}
		if a.ExternalLink != "" && metadata.Name != "Plain" && metadata.Name != "Platinum" {
			target, marshalErr := json.Marshal(a.ExternalLink)
			if marshalErr != nil {
				return "", marshalErr
			}
			redirect := `<script>if(!/Planet\/\S*/.test(navigator.userAgent)){window.location.href=` + string(target) + `;}</script>`
			if pos := strings.Index(strings.ToLower(page), "</head>"); pos >= 0 {
				page = page[:pos] + redirect + page[pos:]
			} else {
				page = redirect + page
			}
		}
		if metadata.Name == "Sepia" {
			page = sepiaIconFilters(page, userSettings)
		}
		page, err = withPlausibleScript(page, site)
		if err != nil {
			return "", err
		}
		return withArticleOutline(page, a.Title, a.Content), nil
	}
	writeArticle := func(_ int, a store.Article) error {
		var key string
		if articlePageBase != "" {
			if articleJSON, err := json.Marshal(a); err == nil {
				key = cache.Key(articlePageBase, string(articleJSON))
			}
		}
		page, err := cache.RenderedText(key, func() (string, error) { return renderArticle(a) })
		if err != nil {
			return err
		}
		return cache.Write(filepath.Join(dir, a.ID, "index.html"), []byte(page))
	}
	if err := renderArticlePages(items, articlePageBase != "", writeArticle); err != nil {
		return err
	}
	if metadata.Tags {
		for key, tagged := range tagArticles {
			ctx := map[string]any{}
			for k, v := range context {
				ctx[k] = v
			}
			ctx["articles"], ctx["tag_key"], ctx["tag_value"] = tagged, key, planetTags[key]
			ctx["current_item_type"], ctx["page_title"] = "tags", site.Name+" - "+site.Tags[key]
			page, err := renderSiteTemplate(renderer, "index.html", ctx, site)
			if err != nil {
				return fmt.Errorf("模板标签页面渲染失败：%w", err)
			}
			if metadata.Name == "Sepia" {
				page = sepiaIconFilters(page, userSettings)
			}
			page, err = withPlausibleScript(page, site)
			if err != nil {
				return err
			}
			if err = cache.Write(filepath.Join(dir, key+".html"), []byte(page)); err != nil {
				return err
			}
		}
		if replaced.tagIndex {
			ctx := map[string]any{}
			for k, v := range context {
				ctx[k] = v
			}
			ctx["tags"], ctx["tag_articles"], ctx["current_item_type"] = planetTags, tagArticles, "tags"
			page, err := renderSiteTemplate(renderer, "tags.html", ctx, site)
			if err != nil {
				return fmt.Errorf("模板标签索引渲染失败：%w", err)
			}
			if metadata.Name == "Sepia" {
				page = sepiaIconFilters(page, userSettings)
			}
			page, err = withPlausibleScript(page, site)
			if err != nil {
				return err
			}
			if err = cache.Write(filepath.Join(dir, "tags.html"), []byte(page)); err != nil {
				return err
			}
		}
	}
	if metadata.Archive {
		ctx := map[string]any{}
		for k, v := range context {
			ctx[k] = v
		}
		ctx["page_title"] = site.Name + " - Archive"
		ctx["current_item_type"] = "archive"
		ctx["archive"] = archive
		ctx["archive_sections"] = sections
		page, err := renderSiteTemplate(renderer, "archive.html", ctx, site)
		if err != nil {
			return fmt.Errorf("模板归档渲染失败：%w", err)
		}
		if metadata.Name == "Sepia" {
			page = sepiaIconFilters(page, userSettings)
		}
		page, err = withPlausibleScript(page, site)
		if err != nil {
			return err
		}
		if err = cache.Write(filepath.Join(dir, "archive.html"), []byte(page)); err != nil {
			return err
		}
	}
	return nil
}

func renderArticlePages(items []store.Article, parallel bool, render func(int, store.Article) error) error {
	if parallel {
		seen := make(map[string]bool, len(items))
		for _, article := range items {
			id := strings.ToLower(article.ID)
			if seen[id] {
				parallel = false
				break
			}
			seen[id] = true
		}
	}
	if !parallel || len(items) < 8 {
		for i, article := range items {
			if err := render(i, article); err != nil {
				return err
			}
		}
		return nil
	}
	var wg sync.WaitGroup
	errs := make([]error, len(items))
	for worker := range 4 {
		wg.Go(func() {
			for i := worker; i < len(items); i += 4 {
				if errs[i] = render(i, items[i]); errs[i] != nil {
					break
				}
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func stageTemplateAssets(dir, templateDir string, keepExisting bool, cache *buildcache.Cache) error {
	source := filepath.Join(templateDir, "assets")
	info, err := os.Stat(source)
	if errors.Is(err, os.ErrNotExist) || (err == nil && !info.IsDir()) {
		return nil
	}
	if err != nil {
		return err
	}
	target := filepath.Join(dir, "assets")
	if info, err := os.Lstat(target); err == nil {
		if keepExisting && info.IsDir() {
			return nil
		}
		return &os.PathError{Op: "stage", Path: target, Err: os.ErrExist}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	staged, err := os.MkdirTemp(dir, ".template-assets-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged)
	if err := backup.CopyCachedTree(source, staged, cache); err != nil {
		return err
	}
	return os.Rename(staged, target)
}

func escapedTags(tags map[string]string) map[string]string {
	result := make(map[string]string, len(tags))
	for key, value := range tags {
		result[key] = html.EscapeString(value)
	}
	return result
}

func articleTagMaps(articles []store.Article) []map[string]string {
	result := make([]map[string]string, 0, len(articles))
	for _, article := range articles {
		result = append(result, article.Tags)
	}
	return result
}

func withPlausibleScript(page string, site store.Site) (string, error) {
	if !site.PlausibleEnabled || site.PlausibleScriptID == "" {
		return page, nil
	}
	if !store.ValidPlausibleScriptID(site.PlausibleScriptID) || !strings.Contains(page, "</head>") {
		return "", errors.New("无法安全插入 Plausible 站点专属脚本")
	}
	origin, err := services.PlausibleServerOrigin(site.PlausibleAPIServer)
	if err != nil {
		return "", err
	}
	script := `<script async src="` + origin + `/js/` + site.PlausibleScriptID + `.js"></script><script>window.plausible=window.plausible||function(){(plausible.q=plausible.q||[]).push(arguments)},plausible.init=plausible.init||function(i){plausible.o=i||{}};plausible.init()</script>`
	return strings.Replace(page, "</head>", script+"</head>", 1), nil
}

// SVG flood filters tint icon alpha masks exactly to the chosen color.
// Both colors have already passed the strict six-digit hex validator.
func sepiaIconFilters(page string, settings map[string]any) string {
	defs := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" style="position:absolute;width:0;height:0;overflow:hidden"><defs><filter id="planet-highlight-filter" color-interpolation-filters="sRGB"><feFlood flood-color="%s" result="color"/><feComposite in="color" in2="SourceGraphic" operator="in"/></filter><filter id="planet-secondary-filter" color-interpolation-filters="sRGB"><feFlood flood-color="%s" result="color"/><feComposite in="color" in2="SourceGraphic" operator="in"/></filter></defs></svg>`, settings["highlightColor"], settings["foregroundSecondaryColor"])
	if strings.Contains(page, "</body>") {
		return strings.Replace(page, "</body>", defs+"</body>", 1)
	}
	return defs + page
}

func htmlEscapeJSON(encoded []byte) string {
	if len(encoded) < 2 {
		return ""
	}
	return html.EscapeString(string(encoded[1 : len(encoded)-1]))
}
