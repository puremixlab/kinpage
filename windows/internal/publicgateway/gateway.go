// Package publicgateway builds public site and article links for the selected IPFS gateway.
package publicgateway

import (
	"net/url"
	"strings"

	"windows/internal/store"
)

const (
	Ethna    = "ethna.me"
	EthLimo  = "eth.limo"
	EthSucks = "eth.sucks"
	Aleph    = "aleph"
	Default  = Ethna
)

// Normalize returns the saved gateway ID or the default for an unset or unknown ID.
func Normalize(raw string) string {
	id := strings.ToLower(strings.TrimSpace(raw))
	switch id {
	case Ethna, EthLimo, EthSucks, Aleph:
		return id
	default:
		return Default
	}
}

// BaseURL returns the HTTPS origin for path-based IPFS and IPNS links.
func BaseURL(gateway string) string {
	host := Normalize(gateway)
	switch host {
	case Aleph:
		host = "ipfs.aleph.cloud"
	case EthLimo:
		// eth.limo serves content through ENS names.
		host = Default
	}
	return "https://" + host
}

func isSubdomainIPNS(name string) bool {
	if len(name) == 0 || len(name) > 63 {
		return false
	}
	lower := strings.ToLower(name)
	if !strings.HasPrefix(lower, "k51") && !strings.HasPrefix(lower, "bafz") {
		return false
	}
	for i := 0; i < len(lower); i++ {
		ch := lower[i]
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')) {
			return false
		}
	}
	return true
}

func ipnsURL(gateway, ipns string) string {
	name := strings.TrimSpace(ipns)
	if name == "" || strings.ContainsAny(name, "\\/\t\r\n ?#@") {
		return ""
	}
	lower := strings.ToLower(name)
	switch gateway {
	case EthSucks:
		if isSubdomainIPNS(name) {
			return "https://" + lower + ".eth.sucks/"
		}
		if strings.HasSuffix(lower, ".eth") {
			return "https://" + lower + ".sucks/"
		}
		// Legacy IPNS names such as Qm... and 12D3... use a path gateway.
		return BaseURL(Aleph) + "/ipns/" + url.PathEscape(name) + "/"
	case EthLimo:
		if strings.HasSuffix(lower, ".eth") {
			return "https://" + lower + ".limo/"
		}
	case Ethna:
		if label, ok := strings.CutSuffix(lower, ".eth"); ok && label != "" && !strings.Contains(label, ".") {
			return "https://" + label + ".ethna.me/"
		}
	}
	return BaseURL(gateway) + "/ipns/" + url.PathEscape(name) + "/"
}

func cidURL(gateway, cid string) string {
	cid = strings.TrimSpace(cid)
	if cid == "" || strings.ContainsAny(cid, "\\/\t\r\n ?#@") {
		return ""
	}
	if gateway == EthSucks && len(cid) <= 63 {
		return "https://" + strings.ToLower(cid) + ".eth.sucks/"
	}
	return BaseURL(gateway) + "/ipfs/" + url.PathEscape(cid) + "/"
}

func siteDomainURL(gateway, domain string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimRight(d, "/")
	if !store.ValidSiteDomain(d) {
		return ""
	}
	switch {
	case strings.HasSuffix(d, ".eth"):
		return ipnsURL(gateway, d)
	case strings.HasSuffix(d, ".sol"):
		return "https://" + d + ".build/"
	case strings.HasSuffix(d, ".bit"):
		return "https://" + d + ".site/"
	default:
		return "https://" + d + "/"
	}
}

// SiteURL returns the site address with a trailing slash, or an empty string if unavailable.
func SiteURL(gateway string, site store.Site) string {
	gateway = Normalize(gateway)
	if address := siteDomainURL(gateway, site.Domain); address != "" {
		return address
	}
	if address := ipnsURL(gateway, site.IPNS); address != "" {
		return address
	}
	return cidURL(gateway, site.LastPublishedCID)
}

// ArticleURL appends the escaped slug or article ID to a site URL with a trailing slash.
func ArticleURL(base string, article store.Article) string {
	if base == "" {
		return ""
	}
	if slug := strings.Trim(strings.TrimSpace(article.Slug), "/"); slug != "" {
		return base + url.PathEscape(slug) + "/"
	}
	if id := strings.Trim(strings.TrimSpace(article.ID), "/"); id != "" {
		return base + url.PathEscape(id) + "/"
	}
	return base
}
