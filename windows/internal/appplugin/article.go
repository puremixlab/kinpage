package appplugin

import (
	"context"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const maxArticleBytes = 2 << 20

type Article struct {
	SourceURL string `json:"sourceUrl"`
	Title     string `json:"title"`
	Excerpt   string `json:"excerpt"`
	Author    string `json:"author,omitempty"`
}

func ArticleURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) > 4096 {
		return "", errors.New("invalid-url")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("invalid-url")
	}
	port := u.Port()
	if port != "" && (u.Scheme == "http" && port != "80" || u.Scheme == "https" && port != "443") {
		return "", errors.New("invalid-url")
	}
	u.Host, u.Fragment, u.RawFragment = strings.ToLower(u.Host), "", ""
	if port != "" {
		u.Host = strings.TrimSuffix(u.Host, ":"+port)
	}
	if u.Path == "" {
		u.Path = "/"
	}
	return u.String(), nil
}

var syntheticDNSRange = netip.MustParsePrefix("198.18.0.0/15")

var reservedIPv4 = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	syntheticDNSRange,
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
}
var globalIPv6 = netip.MustParsePrefix("2000::/3")
var reservedIPv6 = []netip.Prefix{
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	prefixes := reservedIPv4
	if ip.Is6() {
		if !globalIPv6.Contains(ip) {
			return false
		}
		prefixes = reservedIPv6
	}
	for _, prefix := range prefixes {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func dialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	if needsPublicDNS(host, ips) {
		ips, err = resolvePublicDNS(ctx, host)
		if err != nil {
			return nil, err
		}
	}
	for _, ip := range ips {
		if !publicAddress(ip) {
			return nil, errors.New("public article address required")
		}
	}
	dialer := net.Dialer{Timeout: 4 * time.Second}
	for _, ip := range ips {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, errors.New("could not connect to article")
}

func FetchArticle(ctx context.Context, raw string) (Article, error) {
	address, err := ArticleURL(raw)
	if err != nil {
		return Article{}, err
	}
	transport := &http.Transport{DialContext: dialPublic, MaxResponseHeaderBytes: 64 << 10}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport,
		Timeout:   15 * time.Second,
		CheckRedirect: func(req *http.Request, prior []*http.Request) error {
			_, err := ArticleURL(req.URL.String())
			if err != nil || len(prior) >= 5 || prior[len(prior)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("article redirect refused")
			}
			req.Header.Del("Referer")
			return nil
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Article{}, errors.New("invalid-url")
	}
	req.Header.Set("Accept", "text/html, application/xhtml+xml")
	req.Header.Set("User-Agent", "Kinpage Idea Inbox")
	resp, err := client.Do(req)
	if err != nil {
		return Article{}, errors.New("fetch-failed")
	}
	defer resp.Body.Close()
	contentType := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)
	if resp.StatusCode != http.StatusOK || mediaType != "text/html" && mediaType != "application/xhtml+xml" {
		return Article{}, errors.New("no-article")
	}
	body, err := charset.NewReader(io.LimitReader(resp.Body, maxArticleBytes+1), contentType)
	if err != nil {
		return Article{}, errors.New("no-article")
	}
	finalURL, err := ArticleURL(resp.Request.URL.String())
	if err != nil {
		return Article{}, err
	}
	return parseArticle(body, finalURL)
}

func parseArticle(body io.Reader, source string) (Article, error) {
	data, err := io.ReadAll(io.LimitReader(body, maxArticleBytes+1))
	if err != nil || len(data) > maxArticleBytes {
		return Article{}, errors.New("no-article")
	}
	doc, err := html.Parse(strings.NewReader(string(data)))
	if err != nil {
		return Article{}, errors.New("no-article")
	}
	var article, main, page *html.Node
	var title, heading, metaTitle, author string
	walkArticle(doc, func(n *html.Node) {
		switch n.Data {
		case "article":
			if article == nil {
				article = n
			}
		case "main":
			main = n
		case "body":
			page = n
		case "title":
			title = visibleText(n)
		case "h1":
			if heading == "" {
				heading = visibleText(n)
			}
		case "meta":
			var key, value string
			for _, a := range n.Attr {
				switch a.Key {
				case "name", "property":
					key = strings.ToLower(a.Val)
				case "content":
					value = strings.TrimSpace(a.Val)
				}
			}
			switch key {
			case "og:title":
				metaTitle = value
			case "author":
				author = value
			}
		}
	})
	var excerpt string
	for _, candidate := range []*html.Node{article, main, page} {
		if candidate == nil {
			continue
		}
		var paragraphs []string
		walkArticle(candidate, func(n *html.Node) {
			if n.Data == "p" {
				if text := visibleText(n); text != "" {
					paragraphs = append(paragraphs, text)
				}
			}
		})
		excerpt = strings.Join(paragraphs, "\n\n")
		if excerpt != "" {
			break
		}
	}
	if excerpt == "" && article != nil {
		excerpt = visibleText(article)
	}
	if excerpt == "" {
		return Article{}, errors.New("no-article")
	}
	for _, candidate := range []string{metaTitle, heading, title, source} {
		if candidate != "" {
			title = candidate
			break
		}
	}
	return Article{SourceURL: source, Title: limitRunes(title, 160), Excerpt: limitRunes(excerpt, 10000), Author: limitRunes(author, 160)}, nil
}

func walkArticle(n *html.Node, visit func(*html.Node)) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "script", "style", "template", "noscript", "nav", "aside", "footer", "form", "svg", "iframe":
			return
		}
	}
	visit(n)
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		walkArticle(child, visit)
	}
}

func visibleText(n *html.Node) string {
	var out strings.Builder
	walkArticle(n, func(item *html.Node) {
		if item.Type == html.TextNode {
			out.WriteString(item.Data)
		}
		if item.Type == html.ElementNode && item.Data == "br" {
			out.WriteByte(' ')
		}
	})
	return strings.Join(strings.Fields(out.String()), " ")
}

func limitRunes(text string, limit int) string {
	for offset := range text {
		if limit == 0 {
			return text[:offset]
		}
		limit--
	}
	return text
}
