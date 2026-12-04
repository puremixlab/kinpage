package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo"
	xhtml "golang.org/x/net/html"
	"windows/internal/backup"
	"windows/internal/preview"
	"windows/internal/publicgateway"
	"windows/internal/services"
	"windows/internal/store"
)

type TelegramInfo struct {
	Configured  bool   `json:"configured"`
	ChatID      string `json:"chatId"`
	ChatTitle   string `json:"chatTitle"`
	SyncedCount int    `json:"syncedCount"`
	Pending     bool   `json:"pending"`
}

func (l *Library) telegramClient() services.TelegramAPI {
	if l.telegramAPI != nil {
		return l.telegramAPI
	}
	return services.NewTelegramClient()
}

func (l *Library) telegramSite(siteID string) (store.Site, []store.Article, json.RawMessage, string, error) {
	s, err := l.open()
	if err != nil {
		return store.Site{}, nil, nil, "", err
	}
	site, articles, raw, err := s.PublicationSnapshot(siteID)
	if err != nil {
		return store.Site{}, nil, nil, "", err
	}
	root, err := mygo.App.Path(mygo.PathUserData)
	return site, articles, raw, root, err
}

func (l *Library) TelegramInfo(siteID string) (TelegramInfo, error) {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	_, _, _, root, err := l.telegramSite(siteID)
	if err != nil {
		return TelegramInfo{}, err
	}
	cfg, err := services.LoadTelegramConfig(root, siteID)
	if err != nil {
		return TelegramInfo{}, err
	}
	info := TelegramInfo{Configured: cfg.Token != "", ChatID: cfg.ChatID, ChatTitle: cfg.ChatTitle}
	for _, message := range cfg.Messages {
		if message.MessageID > 0 {
			info.SyncedCount++
		}
		info.Pending = info.Pending || message.Pending
	}
	return info, nil
}

// ConfigureTelegram only resolves the target. Publication is a separate action.
func (l *Library) ConfigureTelegram(siteID, chatID, token string) error {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	_, _, _, root, err := l.telegramSite(siteID)
	if err != nil {
		return err
	}
	chatID, token = strings.TrimSpace(chatID), strings.TrimSpace(token)
	if !services.ValidTelegramTarget(chatID) {
		return errors.New("请输入 Telegram 群组或频道的负数 ID 或 @username")
	}
	old, err := services.LoadTelegramConfig(root, siteID)
	if err != nil {
		return err
	}
	if token == "" {
		if old.Token == "" || old.ChatID != chatID {
			return errors.New("首次配置或更换目标时请填写 Bot Token")
		}
		token = old.Token
	}
	if !services.ValidTelegramToken(token) {
		return errors.New("Telegram Bot Token 格式无效")
	}
	chat, err := l.telegramClient().ResolveChat(token, chatID)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(chat.ID, "-") || !services.ValidTelegramTarget(chat.ID) || (chat.Type != "group" && chat.Type != "supergroup" && chat.Type != "channel") {
		return errors.New("Telegram 目标必须是群组或频道")
	}
	cfg := services.TelegramConfig{Token: token, ChatID: chat.ID, ChatTitle: chat.Title}
	// Token rotation for the same bot keeps the bot's existing messages.
	if old.ChatID == chat.ID && strings.SplitN(old.Token, ":", 2)[0] == strings.SplitN(token, ":", 2)[0] {
		cfg.Messages = old.Messages
	}
	return services.SaveTelegramConfig(root, siteID, cfg)
}

func (l *Library) DisableTelegram(siteID string) error {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	_, _, _, root, err := l.telegramSite(siteID)
	if err != nil {
		return err
	}
	return services.DeleteTelegramConfig(root, siteID)
}

func (l *Library) RetryTelegram(siteID string) (int, error) {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	site, articles, raw, root, err := l.telegramSite(siteID)
	if err != nil {
		return 0, err
	}
	if site.LastPublishedCID == "" || site.IPNS == "" || site.PublishPending || site.ContentRevision != site.PublishedRevision {
		return 0, errors.New("请先成功发布当前站点版本，再同步到 Telegram")
	}
	cfg, err := services.LoadTelegramConfig(root, siteID)
	if err != nil {
		return 0, err
	}
	if cfg.Token == "" {
		return 0, errors.New("请先配置 Telegram 同步")
	}
	posts, err := telegramSnapshotPosts(l.selectedPublicGateway(), site, articles, raw)
	if err != nil {
		return 0, err
	}
	return services.SyncTelegram(root, siteID, posts, true, l.telegramClient())
}

// Sync the captured snapshot when Telegram is configured for the site.
func (l *Library) syncPublishedTelegram(root string, site store.Site, articles []store.Article, raw json.RawMessage) string {
	cfg, err := services.LoadTelegramConfig(root, site.ID)
	if err != nil {
		return "无法读取 Telegram 配置：" + err.Error()
	}
	if cfg.Token == "" {
		return ""
	}
	posts, err := telegramSnapshotPosts(l.selectedPublicGateway(), site, articles, raw)
	if err == nil {
		_, err = services.SyncTelegram(root, site.ID, posts, false, l.telegramClient())
	}
	if err != nil {
		return "Telegram 同步未完成：" + err.Error()
	}
	return ""
}

func telegramSnapshotPosts(gateway string, site store.Site, articles []store.Article, raw json.RawMessage) ([]services.TelegramPost, error) {
	if len(raw) > 0 {
		var original struct {
			ID       string `json:"id"`
			Articles []struct {
				ID   string `json:"id"`
				Slug string `json:"slug"`
			} `json:"articles"`
		}
		if json.Unmarshal(raw, &original) != nil || !strings.EqualFold(original.ID, site.ID) {
			return nil, errors.New("无法读取导入站点的文章链接")
		}
		slugs := make(map[string]string)
		for _, entry := range original.Articles {
			if entry.Slug != "" && !backup.ValidArticleSlug(entry.Slug) {
				return nil, errors.New("导入文章的自定义路径无效")
			}
			slugs[strings.ToUpper(entry.ID)] = entry.Slug
		}
		articles = append([]store.Article(nil), articles...)
		for i := range articles {
			if slug, ok := slugs[strings.ToUpper(articles[i].ID)]; ok {
				articles[i].Slug = slug
			}
		}
	}
	return telegramPosts(gateway, site, articles)
}

func telegramPosts(gateway string, site store.Site, articles []store.Article) ([]services.TelegramPost, error) {
	base := publicgateway.SiteURL(gateway, site)
	if base == "" {
		return nil, errors.New("Telegram 文章链接需要已发布的站点地址")
	}
	ordered := append([]store.Article(nil), articles...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Created.Equal(ordered[j].Created) {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].Created.Before(ordered[j].Created)
	})
	posts := make([]services.TelegramPost, 0, len(ordered))
	for _, article := range ordered {
		if article.ArticleType == 1 {
			continue
		}
		if article.SiteID != site.ID {
			return nil, errors.New("Telegram 文章与站点不匹配")
		}
		title := telegramExcerpt(strings.Join(strings.Fields(article.Title), " "), 200)
		if title == "" {
			title = "无标题文章"
		}
		articleURL := publicgateway.ArticleURL(base, article)
		header := "<b>" + escapeTelegramHTML(title) + "</b>"
		footer := escapeTelegramHTML(articleURL)
		// Reserve UTF-16 budget for header + separators + footer inside Telegram's 4096-unit cap.
		overheadUnits := utf16Len(header) + utf16Len(footer) + 4
		summaryBudget := 4096 - overheadUnits
		if summaryBudget < 0 {
			summaryBudget = 0
		}
		summary, err := telegramSummaryHTML(article.Content, 800, summaryBudget)
		if err != nil {
			return nil, err
		}
		text := header + "\n\n"
		if summary != "" {
			text += summary + "\n\n"
		}
		text += footer
		posts = append(posts, services.TelegramPost{ID: article.ID, Text: text, ParseMode: "HTML"})
	}
	return posts, nil
}

func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}

func escapeTelegramHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

func escapeTelegramAttr(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func validTelegramHref(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" {
		return "", false
	}
	return u.String(), true
}

func telegramExcerpt(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}

func telegramSummary(markdown string) (string, error) {
	return telegramSummaryHTML(markdown, 800, 3200)
}

func telegramSummaryHTML(markdown string, maxVisibleRunes, maxTotalUTF16 int) (string, error) {
	if maxVisibleRunes <= 0 || maxTotalUTF16 <= 0 {
		return "", nil
	}
	rendered, err := preview.Markdown(markdown)
	if err != nil {
		return "", errors.New("无法生成 Telegram 文章摘要")
	}
	node, err := xhtml.Parse(strings.NewReader(rendered))
	if err != nil {
		return "", errors.New("无法生成 Telegram 文章摘要")
	}
	var out strings.Builder
	renderTelegramChildren(&out, node, 0, false)
	formatted := normalizeTelegramNewlines(out.String())
	return truncateTelegramHTML(formatted, maxVisibleRunes, maxTotalUTF16), nil
}

func hasAttrClass(n *xhtml.Node, className string) bool {
	for _, attr := range n.Attr {
		if attr.Key == "class" {
			for _, part := range strings.Fields(attr.Val) {
				if part == className {
					return true
				}
			}
		}
	}
	return false
}

func findDescendantIframeSrc(n *xhtml.Node) (src, title string) {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == xhtml.ElementNode && child.Data == "iframe" {
			for _, attr := range child.Attr {
				switch attr.Key {
				case "src":
					src = attr.Val
				case "title":
					title = strings.TrimSpace(attr.Val)
				}
			}
			return src, title
		}
		if s, t := findDescendantIframeSrc(child); s != "" {
			return s, t
		}
	}
	return "", ""
}

func collectPlainText(n *xhtml.Node) string {
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(cur *xhtml.Node) {
		if cur.Type == xhtml.TextNode {
			b.WriteString(cur.Data)
		} else if cur.Type == xhtml.ElementNode && cur.Data == "br" {
			b.WriteByte('\n')
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func renderTelegramChildren(out *strings.Builder, parent *xhtml.Node, boldDepth int, inPre bool) {
	for child := parent.FirstChild; child != nil; child = child.NextSibling {
		renderTelegramNode(out, child, boldDepth, inPre)
	}
}

func renderTelegramNode(out *strings.Builder, n *xhtml.Node, boldDepth int, inPre bool) {
	switch n.Type {
	case xhtml.TextNode:
		text := n.Data
		if !inPre {
			// Collapse incidental HTML source newlines into spaces inside inline flow.
			text = strings.ReplaceAll(text, "\r\n", "\n")
			text = strings.ReplaceAll(text, "\n", " ")
		}
		out.WriteString(escapeTelegramHTML(text))
		return
	case xhtml.DocumentNode:
		renderTelegramChildren(out, n, boldDepth, inPre)
		return
	case xhtml.ElementNode:
	default:
		return
	}

	switch n.Data {
	case "script", "style", "img":
		return
	case "figure":
		if hasAttrClass(n, "planet-youtube-embed") {
			if src, title := findDescendantIframeSrc(n); src != "" {
				if id, ok := preview.ExtractYouTubeID(src); ok {
					out.WriteString("#YouTube ")
					if title != "" && title != "YouTube video player" {
						out.WriteString(escapeTelegramHTML(title))
						out.WriteString(" ")
					}
					out.WriteString("https://www.youtube.com/watch?v=" + id + "\n\n")
					return
				}
			}
		}
		renderTelegramChildren(out, n, boldDepth, inPre)
	case "iframe":
		for _, attr := range n.Attr {
			if attr.Key == "src" {
				if id, ok := preview.ExtractYouTubeID(attr.Val); ok {
					out.WriteString("#YouTube https://www.youtube.com/watch?v=" + id + "\n\n")
					return
				}
			}
		}
	case "h1", "h2", "h3", "h4", "h5", "h6":
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth+1, false)
		s := strings.TrimSpace(inner.String())
		if s != "" {
			if boldDepth == 0 {
				out.WriteString("<b>" + s + "</b>\n\n")
			} else {
				out.WriteString(s + "\n\n")
			}
		}
	case "p":
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth, false)
		s := strings.TrimSpace(inner.String())
		if s != "" {
			out.WriteString(s + "\n\n")
		}
	case "br":
		out.WriteByte('\n')
	case "hr":
		out.WriteString("———\n\n")
	case "blockquote":
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth, false)
		s := strings.TrimSpace(inner.String())
		if s != "" {
			out.WriteString("<blockquote>" + s + "</blockquote>\n\n")
		}
	case "pre":
		codeText := strings.TrimRight(collectPlainText(n), "\r\n")
		if strings.TrimSpace(codeText) != "" {
			out.WriteString("<pre>" + escapeTelegramHTML(codeText) + "</pre>\n\n")
		}
	case "code":
		if inPre {
			out.WriteString(escapeTelegramHTML(collectPlainText(n)))
			return
		}
		codeText := collectPlainText(n)
		if codeText != "" {
			out.WriteString("<code>" + escapeTelegramHTML(codeText) + "</code>")
		}
	case "strong", "b":
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth+1, false)
		s := inner.String()
		if strings.TrimSpace(s) != "" {
			if boldDepth == 0 {
				out.WriteString("<b>" + s + "</b>")
			} else {
				out.WriteString(s)
			}
		}
	case "em", "i":
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth, false)
		if strings.TrimSpace(inner.String()) != "" {
			out.WriteString("<i>" + inner.String() + "</i>")
		}
	case "del", "s", "strike":
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth, false)
		if strings.TrimSpace(inner.String()) != "" {
			out.WriteString("<s>" + inner.String() + "</s>")
		}
	case "u", "ins":
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth, false)
		if strings.TrimSpace(inner.String()) != "" {
			out.WriteString("<u>" + inner.String() + "</u>")
		}
	case "a":
		var rawHref string
		for _, attr := range n.Attr {
			if attr.Key == "href" {
				rawHref = attr.Val
				break
			}
		}
		var inner strings.Builder
		renderTelegramChildren(&inner, n, boldDepth, false)
		label := strings.TrimSpace(inner.String())
		if href, ok := validTelegramHref(rawHref); ok {
			if label == "" {
				label = escapeTelegramHTML(href)
			}
			out.WriteString(`<a href="` + escapeTelegramAttr(href) + `">` + label + `</a>`)
		} else {
			out.WriteString(inner.String())
		}
	case "ul", "ol":
		idx := 0
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.ElementNode && child.Data == "li" {
				idx++
				var item strings.Builder
				renderTelegramChildren(&item, child, boldDepth, false)
				line := strings.TrimSpace(item.String())
				if line != "" {
					if n.Data == "ol" {
						out.WriteString(fmt.Sprintf("%d. %s\n", idx, line))
					} else {
						out.WriteString("• " + line + "\n")
					}
				}
			}
		}
		out.WriteByte('\n')
	default:
		renderTelegramChildren(out, n, boldDepth, inPre)
	}
}

func normalizeTelegramNewlines(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var cleaned []string
	blankCount := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			blankCount++
			if blankCount <= 1 && len(cleaned) > 0 {
				cleaned = append(cleaned, "")
			}
			continue
		}
		blankCount = 0
		cleaned = append(cleaned, strings.TrimRight(line, " \t"))
	}
	return strings.TrimSpace(strings.Join(cleaned, "\n"))
}

// truncateTelegramHTML trims formatted Telegram HTML to at most maxVisibleRunes
// visible characters and maxTotalUTF16 raw UTF-16 code units, closing any open
// tags in reverse order when truncated.
func truncateTelegramHTML(htmlText string, maxVisibleRunes, maxTotalUTF16 int) string {
	if htmlText == "" || maxVisibleRunes <= 0 || maxTotalUTF16 <= 0 {
		return ""
	}
	if len([]rune(htmlText)) <= maxVisibleRunes && utf16Len(htmlText) <= maxTotalUTF16 {
		return htmlText
	}

	var out strings.Builder
	var stack []string
	visible := 0
	rawUTF16 := 0
	truncated := false

	closingLen := func() int {
		n := 0
		for _, tag := range stack {
			n += 3 + len(tag) // "</tag>"
		}
		return n
	}

	i := 0
	for i < len(htmlText) {
		if htmlText[i] == '<' {
			end := strings.IndexByte(htmlText[i:], '>')
			if end < 0 {
				break
			}
			rawTag := htmlText[i : i+end+1]
			tagUTF16 := utf16Len(rawTag)
			isClosing := strings.HasPrefix(rawTag, "</")
			tagName := strings.Trim(strings.Fields(strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(rawTag, "</"), "<"), ">"))[0], "/")
			tagName = strings.ToLower(tagName)

			if isClosing {
				if rawUTF16+tagUTF16 <= maxTotalUTF16 {
					out.WriteString(rawTag)
					rawUTF16 += tagUTF16
					if len(stack) > 0 && stack[len(stack)-1] == tagName {
						stack = stack[:len(stack)-1]
					}
				}
				i += end + 1
				continue
			}

			// Opening tag: ensure room for both opening and eventual closing tag + ellipsis.
			extraClosing := 3 + len(tagName)
			if rawUTF16+tagUTF16+closingLen()+extraClosing+1 > maxTotalUTF16 {
				truncated = true
				break
			}
			out.WriteString(rawTag)
			rawUTF16 += tagUTF16
			stack = append(stack, tagName)
			i += end + 1
			continue
		}

		// Entity or single rune.
		token := ""
		if htmlText[i] == '&' {
			if semi := strings.IndexByte(htmlText[i:], ';'); semi > 1 && semi <= 10 {
				token = htmlText[i : i+semi+1]
			}
		}
		if token == "" {
			r, size := decodeFirstRune(htmlText[i:])
			token = string(r)
			_ = size
		}
		tokenUTF16 := utf16Len(token)
		if visible+1 > maxVisibleRunes || rawUTF16+tokenUTF16+closingLen()+1 > maxTotalUTF16 {
			truncated = true
			break
		}
		out.WriteString(token)
		visible++
		rawUTF16 += tokenUTF16
		i += len(token)
	}

	if truncated {
		if rawUTF16+1+closingLen() <= maxTotalUTF16 {
			out.WriteRune('…')
		}
	}
	for j := len(stack) - 1; j >= 0; j-- {
		out.WriteString("</" + stack[j] + ">")
	}
	return strings.TrimSpace(out.String())
}

func decodeFirstRune(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return 0, 0
}
