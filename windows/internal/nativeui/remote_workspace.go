package nativeui

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"rsc.io/qr"
	"windows/internal/remoteworkspace"
)

type remoteWorkspaceBackend interface {
	RemoteWorkspaceStatus() (remoteworkspace.Status, error)
	DefaultRemoteRelay() string
	ConfigureRemoteWorkspace(string) error
	NewRemotePairing() (remoteworkspace.Pairing, error)
	RevokeRemoteDevice(string) error
}

type remoteWorkspaceState struct {
	relay         string
	pairing       remoteworkspace.Pairing
	bitmap        *ui.Bitmap
	confirmRevoke bool
	revoke        remoteworkspace.Device
}

func (a *App) viewRemoteWorkspace(c *ui.Context) {
	backend, ok := a.backend.(remoteWorkspaceBackend)
	if !ok {
		return
	}
	status, err := backend.RemoteWorkspaceStatus()
	pal := a.pal
	if err != nil {
		ui.Text(c, err.Error()).FontSize(12).TextColor(pal.danger)
		return
	}
	m := &a.toolsModal
	state := &m.remote
	managedRelay := backend.DefaultRemoteRelay()
	macHighlightCard(c, pal, m.highlightID == "global-remote-workspace", func() {
		label, dot := a.t("settings.remote.off"), pal.muted
		if status.Connected {
			label, dot = a.t("settings.remote.online"), pal.green
		} else if status.Relay != "" {
			label = a.t("settings.remote.reconnecting")
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(8, 8).Radius(4).Background(dot)
			ui.Text(c, label).Font(macPlanetFont).FontWeight(600).FontSize(13).TextColor(pal.prefsInk)
		})
		if managedRelay == "" {
			macField(c, a.t("settings.remote.address"), "", pal, func() {
				ui.TextInput(c.Key("remote-relay-address"), &state.relay).Placeholder("https://").AlignSelf(ui.Stretch)
			})
		}
		ui.Row(c).Gap(8).Wrap().Children(func() {
			origin := strings.TrimSpace(state.relay)
			if managedRelay != "" {
				origin = managedRelay
			}
			if origin != "" && origin != status.Relay && macSecondaryButton(c, "remote-relay-connect", a.t("settings.remote.enable"), pal) {
				a.setRemoteRelay(backend, origin)
			}
			if status.Relay != "" && macSecondaryButton(c, "remote-relay-off", a.t("settings.remote.disable"), pal) {
				a.setRemoteRelay(backend, "")
			}
			if status.Connected && macSecondaryButton(c, "remote-relay-pair", a.t("settings.remote.newPairing"), pal) {
				a.generateRemoteQR(backend)
			}
		})
	})
	if state.bitmap != nil && status.Connected && status.PairingEnd.Equal(state.pairing.ExpiresAt) && time.Now().Before(status.PairingEnd) {
		macInsetCard(c, pal, func() {
			ui.Text(c, a.tf("settings.remote.scan", status.PairingEnd.Local().Format("15:04"))).Font(macPlanetFont).FontSize(13).TextColor(pal.prefsInk)
			ui.Image(c, state.bitmap).Size(260, 260)
			if macSecondaryButton(c, "remote-copy-link", a.t("settings.remote.copy"), pal) {
				a.copyToClipboard(c, state.pairing.Link, a.t("settings.remote.copied"))
			}
		})
	}
	macInsetCard(c, pal, func() {
		ui.Text(c, a.t("settings.remote.devices")).Font(macPlanetFont).FontWeight(600).FontSize(13).TextColor(pal.prefsInk)
		if len(status.Devices) == 0 {
			ui.Text(c, a.t("settings.remote.noDevices")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
		}
		for _, device := range status.Devices {
			ui.Row(c.Key(device.ID)).Gap(12).AlignItems(ui.Center).Justify(ui.SpaceBetween).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, device.Name).Font(macPlanetFont).FontSize(13).TextColor(pal.prefsInk)
					ui.Text(c, device.PairedAt.Local().Format("2006-01-02 15:04")).Font(macPlanetFont).FontSize(11).TextColor(pal.muted)
				})
				if macSecondaryButton(c, "remote-device-revoke-"+device.ID, a.t("settings.remote.revoke"), pal) {
					state.revoke, state.confirmRevoke = device, true
				}
			})
		}
	})
}

func (a *App) setRemoteRelay(backend remoteWorkspaceBackend, origin string) {
	m := &a.toolsModal
	if err := backend.ConfigureRemoteWorkspace(origin); err != nil {
		m.err = err.Error()
		return
	}
	status, _ := backend.RemoteWorkspaceStatus()
	m.remote.relay, m.remote.bitmap, m.err = status.Relay, nil, ""
}

func (a *App) generateRemoteQR(backend remoteWorkspaceBackend) {
	m := &a.toolsModal
	pairing, err := backend.NewRemotePairing()
	if err == nil {
		var encoded *qr.Code
		encoded, err = qr.Encode(pairing.Link, qr.M)
		if err == nil {
			m.remote.bitmap, err = ui.DecodeBitmap(encoded.PNG())
		}
	}
	if err != nil {
		m.err = err.Error()
		return
	}
	m.remote.pairing, m.err = pairing, ""
}

func (a *App) viewRevokeRemoteDevice(c *ui.Context) {
	m := &a.toolsModal
	if !m.open || !m.remote.confirmRevoke {
		return
	}
	if macConfirmSheet(c, &m.remote.confirmRevoke, a.t("settings.remote.revoke"),
		a.tf("settings.remote.revokeConfirm", m.remote.revoke.Name), a.t("common.cancel"),
		a.t("settings.remote.revoke"), true, a.pal) {
		if err := a.backend.(remoteWorkspaceBackend).RevokeRemoteDevice(m.remote.revoke.ID); err != nil {
			m.err = err.Error()
		} else {
			m.err = ""
		}
	}
}
