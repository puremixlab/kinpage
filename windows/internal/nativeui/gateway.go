package nativeui

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/store"
)

const (
	GatewayEthSucks = "eth.sucks"
	GatewayAleph    = "aleph"
	GatewayDwebLink = "dweb.link"
	GatewayIPFSIO   = "ipfs.io"
)

type publicGatewayOption struct {
	ID          string
	Label       string
	RateLimited bool
}

var publicGatewayOptions = []publicGatewayOption{
	{ID: GatewayEthSucks, Label: "eth.sucks"},
	{ID: GatewayAleph, Label: "Aleph Cloud"},
	{ID: GatewayDwebLink, Label: "dweb.link", RateLimited: true},
	{ID: GatewayIPFSIO, Label: "ipfs.io", RateLimited: true},
}

// NormalizePublicGateway validates a saved gateway ID and falls back to eth.sucks.
func NormalizePublicGateway(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case GatewayEthSucks:
		return GatewayEthSucks
	case GatewayAleph:
		return GatewayAleph
	case GatewayDwebLink:
		return GatewayDwebLink
	case GatewayIPFSIO:
		return GatewayIPFSIO
	default:
		return GatewayEthSucks
	}
}

func isRateLimitedPublicGateway(gw string) bool {
	g := NormalizePublicGateway(gw)
	return g == GatewayIPFSIO || g == GatewayDwebLink
}

func publicGatewayLabel(gw string) string {
	g := NormalizePublicGateway(gw)
	for _, opt := range publicGatewayOptions {
		if opt.ID == g {
			return opt.Label
		}
	}
	return "eth.sucks"
}

func publicGatewayHost(gw string) string {
	switch NormalizePublicGateway(gw) {
	case GatewayAleph:
		return "ipfs.aleph.cloud"
	case GatewayDwebLink:
		return "dweb.link"
	case GatewayIPFSIO:
		return "ipfs.io"
	default:
		return "eth.sucks"
	}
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

func publicGatewayIPNSURL(gw, ipns string) string {
	name := strings.TrimSpace(ipns)
	if name == "" || strings.ContainsAny(name, "\\/\t\r\n ?#@") {
		return ""
	}
	g := NormalizePublicGateway(gw)
	if g == GatewayEthSucks {
		if isSubdomainIPNS(name) {
			return "https://" + strings.ToLower(name) + ".eth.sucks/"
		}
		if strings.HasSuffix(strings.ToLower(name), ".eth") {
			return "https://" + strings.ToLower(name) + ".sucks/"
		}
		// Fallback for non-subdomain IPNS names (e.g. Qm... / 12D3...).
		return "https://ipfs.aleph.cloud/ipns/" + url.PathEscape(name) + "/"
	}
	return "https://" + publicGatewayHost(g) + "/ipns/" + url.PathEscape(name) + "/"
}

func publicGatewayCIDURL(gw, cid string) string {
	c := strings.TrimSpace(cid)
	if c == "" || strings.ContainsAny(c, "\\/\t\r\n ?#@") {
		return ""
	}
	g := NormalizePublicGateway(gw)
	if g == GatewayEthSucks && len(c) <= 63 {
		return "https://" + strings.ToLower(c) + ".eth.sucks/"
	}
	return "https://" + publicGatewayHost(g) + "/ipfs/" + url.PathEscape(c) + "/"
}

func siteDomainURL(gw, domain string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimRight(d, "/")
	if d == "" || len(d) > 253 || strings.ContainsAny(d, "/\\ \t\r\n?#@") || !strings.Contains(d, ".") {
		return ""
	}
	switch {
	case strings.HasSuffix(d, ".eth"):
		return publicGatewayIPNSURL(gw, d)
	case strings.HasSuffix(d, ".sol"):
		return "https://" + d + ".build/"
	case strings.HasSuffix(d, ".bit"):
		return "https://" + d + ".site/"
	default:
		return "https://" + d + "/"
	}
}

// sitePublicURL computes the best public HTTP(S) URL for a site based on its
// custom domain, IPNS key, or last published CID and the chosen public gateway.
func sitePublicURL(gw string, site store.Site) string {
	if u := siteDomainURL(gw, site.Domain); u != "" {
		return u
	}
	if u := publicGatewayIPNSURL(gw, site.IPNS); u != "" {
		return u
	}
	if u := publicGatewayCIDURL(gw, site.LastPublishedCID); u != "" {
		return u
	}
	return ""
}

func siteLocalGatewayURL(localGateway string, site store.Site) string {
	base := strings.TrimRight(strings.TrimSpace(localGateway), "/")
	if base == "" {
		return ""
	}
	if ipns := strings.TrimSpace(site.IPNS); ipns != "" {
		return base + "/ipns/" + url.PathEscape(ipns) + "/"
	}
	if cid := strings.TrimSpace(site.LastPublishedCID); cid != "" {
		return base + "/ipfs/" + url.PathEscape(cid) + "/"
	}
	return ""
}

func articlePathSegment(art store.Article) string {
	if slug := strings.Trim(strings.TrimSpace(art.Slug), "/"); slug != "" {
		return url.PathEscape(slug)
	}
	if id := strings.Trim(strings.TrimSpace(art.ID), "/"); id != "" {
		return url.PathEscape(id)
	}
	return ""
}

// articlePublicURL returns the full public HTTP(S) URL for a published article
// using the selected public gateway (or custom domain).
func articlePublicURL(gw string, site store.Site, art store.Article) string {
	base := sitePublicURL(gw, site)
	if base == "" {
		return ""
	}
	if seg := articlePathSegment(art); seg != "" {
		return base + seg + "/"
	}
	return base
}

// articleLocalGatewayURL returns the local Kubo gateway URL for a published article.
func articleLocalGatewayURL(localGateway string, site store.Site, art store.Article) string {
	base := siteLocalGatewayURL(localGateway, site)
	if base == "" {
		return ""
	}
	if seg := articlePathSegment(art); seg != "" {
		return base + seg + "/"
	}
	return base
}

func (a *App) resolvedLocalGateway() string {
	if gw := strings.TrimSpace(a.ipfsModal.status.Gateway); gw != "" {
		return gw
	}
	if a.backend != nil {
		if st, err := a.backend.IPFSStatus(); err == nil {
			a.ipfsModal.status = st
			return strings.TrimSpace(st.Gateway)
		}
	}
	return ""
}

func (a *App) PublicGateway() string {
	return NormalizePublicGateway(a.publicGateway)
}

func (a *App) SetPublicGateway(gw string) {
	a.publicGateway = NormalizePublicGateway(gw)
	_ = a.maybeSaveLayoutPrefs()
}

func (a *App) publicGatewayBaseURL() string {
	return "https://" + publicGatewayHost(a.PublicGateway())
}

func (a *App) copyToClipboard(c *ui.Context, text, statusMsg string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	if a.copyClipboard != nil {
		a.copyClipboard(text)
	} else if c != nil {
		c.Services().WriteClipboard(text)
	}
	if statusMsg != "" {
		a.setStatus(statusMsg)
	}
}

func (a *App) openSiteURL(c *ui.Context, rawURL string) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return
	}
	opener := a.openExternal
	if opener != nil {
		if err := opener(rawURL); err != nil {
			a.setError(a.tf("status.openBrowserErr", err.Error()))
			return
		}
	} else if c != nil {
		c.Services().OpenURL(rawURL)
	}
	a.setStatus(a.tf("status.siteURLOpened", rawURL))
}

func (a *App) viewAddressRow(c *ui.Context, key, label, value string, openable bool, pal macPalette) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	ui.Row(c.Key(key)).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
		ui.Column(c).Gap(2).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, label).Font(macPlanetFont).FontSize(11.5).FontWeight(500).TextColor(pal.prefsMuted).NoWrap()
			ui.Text(c, value).Font(macPlanetFont).FontSize(12).TextColor(pal.prefsInk).MaxLines(2).Ellipsis("…")
		})
		ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
			if toolbarIconBtn(c, key+"-copy", lucide.Copy(), a.t("common.copy")).Clicked() {
				a.copyToClipboard(c, value, a.tf("status.copiedValue", label))
			}
			if openable && toolbarIconBtn(c, key+"-open", lucide.ExternalLink(), a.t("menu.openInBrowser")).Clicked() {
				a.openSiteURL(c, value)
			}
		})
	})
}
