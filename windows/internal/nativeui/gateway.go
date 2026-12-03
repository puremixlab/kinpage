package nativeui

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/publicgateway"
	"windows/internal/store"
)

type publicGatewayOption struct {
	ID          string
	Label       string
	RateLimited bool
}

var publicGatewayOptions = []publicGatewayOption{
	{ID: publicgateway.Ethna, Label: publicgateway.Ethna},
	{ID: publicgateway.EthSucks, Label: publicgateway.EthSucks},
	{ID: publicgateway.Aleph, Label: "Aleph Cloud"},
	{ID: publicgateway.DwebLink, Label: publicgateway.DwebLink, RateLimited: true},
	{ID: publicgateway.IPFSIO, Label: publicgateway.IPFSIO, RateLimited: true},
}

func isRateLimitedPublicGateway(gw string) bool {
	g := publicgateway.Normalize(gw)
	return g == publicgateway.IPFSIO || g == publicgateway.DwebLink
}

func publicGatewayLabel(gw string) string {
	g := publicgateway.Normalize(gw)
	for _, opt := range publicGatewayOptions {
		if opt.ID == g {
			return opt.Label
		}
	}
	return publicgateway.Default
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

func articleLocalGatewayURL(localGateway string, site store.Site, art store.Article) string {
	return publicgateway.ArticleURL(siteLocalGatewayURL(localGateway, site), art)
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

// PublicGateway returns the current selection and can be called from background jobs.
func (a *App) PublicGateway() string {
	id, _ := a.publicGateway.Load().(string)
	return publicgateway.Normalize(id)
}

func (a *App) SetPublicGateway(gw string) {
	a.publicGateway.Store(publicgateway.Normalize(gw))
	_ = a.maybeSaveLayoutPrefs()
}

func (a *App) publicGatewayBaseURL() string {
	return publicgateway.BaseURL(a.PublicGateway())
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

func normalizeENSName(raw string) string {
	d := strings.ToLower(strings.TrimSpace(raw))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimPrefix(d, "ipns://")
	d = strings.TrimRight(d, "/")
	return d
}

func validENSName(raw string) bool {
	d := normalizeENSName(raw)
	if !strings.HasSuffix(d, ".eth") || len(d) <= len(".eth") {
		return false
	}
	return store.ValidSiteDomain(d)
}

func siteENSName(site store.Site) string {
	if validENSName(site.Domain) {
		return normalizeENSName(site.Domain)
	}
	return ""
}

func formatIPNSDisplay(ipns, ens string) string {
	ipns = strings.TrimSpace(ipns)
	ens = normalizeENSName(ens)
	if !validENSName(ens) {
		ens = ""
	}
	switch {
	case ipns != "" && ens != "":
		return ipns + " · " + ens
	case ipns != "":
		return ipns
	case ens != "":
		return "ipns://" + ens
	default:
		return ""
	}
}

func (a *App) viewAddressRow(c *ui.Context, key, label, value string, openable bool, pal macPalette) {
	a.viewAddressRowWithCopy(c, key, label, value, value, openable, pal)
}

func (a *App) viewAddressRowWithCopy(c *ui.Context, key, label, displayValue, copyValue string, openable bool, pal macPalette) {
	displayValue = strings.TrimSpace(displayValue)
	copyValue = strings.TrimSpace(copyValue)
	if displayValue == "" {
		return
	}
	if copyValue == "" {
		copyValue = displayValue
	}
	ui.Row(c.Key(key)).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
		ui.Column(c).Gap(2).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, label).Font(macPlanetFont).FontSize(11.5).FontWeight(500).TextColor(pal.prefsMuted).NoWrap()
			ui.Text(c, displayValue).Font(macPlanetFont).FontSize(12).TextColor(pal.prefsInk).MaxLines(2).Ellipsis("…")
		})
		ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
			if toolbarIconBtn(c, key+"-copy", lucide.Copy(), a.t("common.copy")).Clicked() {
				a.copyToClipboard(c, copyValue, a.tf("status.copiedValue", label))
			}
			if openable && toolbarIconBtn(c, key+"-open", lucide.ExternalLink(), a.t("menu.openInBrowser")).Clicked() {
				a.openSiteURL(c, copyValue)
			}
		})
	})
}
