package nativeui

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/appplugin"
	"windows/internal/ideainbox"
)

type ideaInboxClient interface {
	Call(context.Context, string, ideainbox.Request) (ideainbox.Result, error)
}

type ideaCallResult struct {
	request ideainbox.Request
	result  ideainbox.Result
	err     error
}

type ideaInboxState struct {
	client                             ideaInboxClient
	data                               ideainbox.Result
	pending                            chan ideaCallResult
	cancel                             context.CancelFunc
	captureOpen, draftOpen, deleteOpen bool
	deleteTarget                       *ideainbox.Entry
	captureMode                        int
	captureText, captureURL            string
	completeIdea, draftSiteID          string
	validation                         string
	listScroll, detailScroll           ui.ScrollState
}

func (a *App) RegisterIdeaInbox(client ideaInboxClient) {
	a.ideaInbox.client = client
	a.plugins = append(a.plugins, nativePlugin{
		id: ideainbox.ID, title: "idea.title", description: "plugins.ideaDesc",
		enabledByDefault: true, rail: pluginRailWorkspace,
		icon: lucide.Lightbulb, open: a.loadIdeaInbox,
		workspace: a.viewIdeaInbox, dialogs: a.viewIdeaDialogs,
		modalOpen: func() bool { return a.ideaInbox.captureOpen || a.ideaInbox.draftOpen || a.ideaInbox.deleteOpen },
		stop:      a.stopIdeaInbox,
	})
}

func (a *App) stopIdeaInbox() {
	s := &a.ideaInbox
	if s.cancel != nil {
		s.cancel()
	}
	*s = ideaInboxState{client: s.client}
}

func (a *App) openIdeaCapture() {
	if !a.pluginEnabledByID(ideainbox.ID) {
		return
	}
	s := &a.ideaInbox
	s.captureOpen, s.completeIdea, s.validation = true, "", ""
}

func (a *App) loadIdeaInbox() {
	s := &a.ideaInbox
	request := ideainbox.Request{Offset: s.data.Offset}
	if s.data.Selected != nil {
		request.IdeaID = s.data.Selected.ID
	}
	a.runIdeaAction("view.open", request)
}

func (a *App) runIdeaAction(method string, request ideainbox.Request) bool {
	s := &a.ideaInbox
	if !a.pluginEnabledByID(ideainbox.ID) || s.client == nil || s.pending != nil {
		return false
	}
	done := make(chan ideaCallResult, 1)
	s.pending = done
	ctx, cancel := context.WithCancel(a.taskContext())
	s.cancel = cancel
	client, invalidate := s.client, a.invalidateWindow
	go func() {
		defer cancel()
		result, err := client.Call(ctx, method, request)
		done <- ideaCallResult{request: request, result: result, err: err}
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
	return true
}

func (a *App) finishIdeaAction() {
	s := &a.ideaInbox
	select {
	case outcome := <-s.pending:
		s.pending = nil
		s.cancel = nil
		if outcome.err != nil {
			key := "idea.failed"
			switch {
			case outcome.request.Action == "delete-idea":
				key = "idea.deleteFailed"
			case outcome.err.Error() == "invalid-url":
				key = "idea.invalidURL"
			}
			a.setError(a.t(key))
			return
		}
		if s.data.Selected == nil || outcome.result.Selected == nil || s.data.Selected.ID != outcome.result.Selected.ID {
			s.detailScroll = ui.ScrollState{}
		}
		s.data = outcome.result
		if outcome.request.Action == "delete-idea" {
			a.setStatus(a.t("idea.deleted"))
		}
		if outcome.request.Action == "add-idea" && strings.TrimSpace(s.captureText) == outcome.request.Text {
			s.captureText, s.completeIdea, s.captureOpen = "", "", false
		}
		if outcome.request.Action == "capture-link" {
			if strings.TrimSpace(s.captureURL) == outcome.request.URL {
				s.captureURL = ""
			}
			if s.data.Selected != nil && s.data.Selected.Status != "" {
				a.setError(a.t("idea.fetchFailed"))
			}
		}
		if draft := outcome.result.Draft; draft != nil {
			if a.mode == viewPlugin && a.activePlugin == ideainbox.ID {
				a.guardUnsaved(func() { a.openDraftByID(draft.SiteID, draft.DraftID) })
			}
			a.setStatus(a.t("idea.draftSaved"))
		}
	default:
	}
}

func (a *App) viewIdeaInbox(c *ui.Context) {
	pal := a.pal
	s := &a.ideaInbox
	ui.Column(c).Fill().Background(pal.canvas).Children(func() {
		ui.Row(c).Height(a.topBarHeight(c)).Padding(0, a.topBarRightPad(c), 0, a.topBarLeftPad(c)).
			AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).DragWindow().Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if a.sidebarCollapsed && toolbarIconBtn(c, "idea-expand", lucide.PanelLeftOpen(), a.t("nav.expandSidebar")).Clicked() {
					a.sidebarCollapsed = false
				}
				ui.Text(c, a.t("idea.workspace")).Font(macPlanetFont).FontSize(15).FontWeight(600).TextColor(pal.ink)
			})
			if macPrimaryButtonSmall(c, "idea-new", a.t("idea.capture"), pal) {
				a.openIdeaCapture()
			}
		})
		hairlineH(c, pal)
		if s.pending != nil {
			ui.Text(c, a.t("idea.working")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted).Padding(8, 20, 8, 20)
		}
		ui.Row(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Width(220).Shrink(0).AlignSelf(ui.Stretch).Padding(12).Gap(8).Background(pal.prefsCanvas).Children(func() {
				ui.Scroll(c.Key("idea-list-scroll")).TrackScroll(&s.listScroll).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
					if len(s.data.Entries) == 0 && s.pending == nil {
						ui.Text(c, a.t("idea.empty")).Font(macPlanetFont).FontSize(13).TextColor(pal.muted)
					}
					ui.Column(c).Gap(4).AlignSelf(ui.Stretch).Children(func() {
						for _, entry := range s.data.Entries {
							bg := pal.prefsCanvas
							if s.data.Selected != nil && s.data.Selected.ID == entry.ID {
								bg = pal.selection
							}
							if interactiveRow(c, "idea-"+entry.ID, entry.Title, bg, pal.hover, pal.active).
								Radius(6).Padding(8).Children(func() {
								ui.Text(c, entry.Title).Font(macPlanetFont).FontSize(13).TextColor(pal.ink).MaxLines(2).Ellipsis("…")
							}).Clicked() {
								a.runIdeaAction("view.action", ideainbox.Request{Action: "open-idea", IdeaID: entry.ID, Offset: s.data.Offset})
							}
						}
					})
				})
				if s.data.Total > ideainbox.PageSize {
					ui.Row(c).Gap(6).Children(func() {
						if s.data.Offset > 0 && macSecondaryButton(c, "idea-prev", a.t("idea.prev"), pal) {
							a.runIdeaAction("view.open", ideainbox.Request{Offset: s.data.Offset - ideainbox.PageSize})
						}
						if s.data.Offset+ideainbox.PageSize < s.data.Total && macSecondaryButton(c, "idea-next", a.t("idea.next"), pal) {
							a.runIdeaAction("view.open", ideainbox.Request{Offset: s.data.Offset + ideainbox.PageSize})
						}
					})
				}
			})
			ui.Box(c).Width(0.5).AlignSelf(ui.Stretch).Shrink(0).Background(pal.line)
			ui.Scroll(c.Key("idea-detail-scroll")).TrackScroll(&s.detailScroll).Grow(1).MinWidth(0).AlignSelf(ui.Stretch).Children(func() {
				ui.Column(c).Gap(12).Padding(22).AlignSelf(ui.Stretch).Children(func() { a.viewIdeaDetail(c) })
			})
		})
	})
}

func (a *App) viewIdeaDetail(c *ui.Context) {
	s, pal := &a.ideaInbox, a.pal
	entry := s.data.Selected
	if entry == nil {
		ui.Text(c, a.t("idea.select")).Font(macPlanetFont).FontSize(13).TextColor(pal.muted)
		return
	}
	ui.Text(c, entry.Title).Font(macPlanetFont).FontSize(22).FontWeight(600).TextColor(pal.ink)
	for _, line := range []string{entry.Author, entry.SourceURL} {
		if line != "" {
			ui.Text(c, line).Font(macPlanetFont).FontSize(12).TextColor(pal.secondary)
		}
	}
	failed := entry.Status != ""
	if failed {
		ui.Text(c, a.t("idea.fetchFailed")).Font(macPlanetFont).FontSize(13).TextColor(pal.secondary)
	}
	if s.pending == nil {
		ui.Row(c).Gap(6).Wrap().Children(func() {
			if failed {
				if macSecondaryButton(c, "idea-retry", a.t("idea.retry"), pal) {
					a.runIdeaAction("task.run", ideainbox.Request{Action: "capture-link", URL: entry.InputURL})
				}
				if macSecondaryButton(c, "idea-complete", a.t("idea.complete"), pal) {
					s.captureMode, s.captureText, s.captureOpen = 0, "", true
					s.completeIdea, s.validation = entry.ID, ""
				}
			} else if macPrimaryButtonSmall(c, "idea-write", a.t("idea.write"), pal) {
				s.draftSiteID, s.draftOpen = "", true
				for _, site := range a.sites {
					if !site.Archived && (s.draftSiteID == "" || site.ID == a.selectedSiteID) {
						s.draftSiteID = site.ID
					}
				}
			}
			if macSecondaryButton(c, "idea-delete", a.t("idea.delete"), pal) {
				s.deleteTarget, s.deleteOpen = entry, true
			}
		})
	}
	if failed {
		return
	}
	for _, paragraph := range strings.Split(entry.Text, "\n\n") {
		ui.Text(c, paragraph).Font(macPlanetFont).FontSize(14).TextColor(pal.ink).AlignSelf(ui.Stretch)
	}
}

func (a *App) viewIdeaDialogs(c *ui.Context) {
	a.viewIdeaCapture(c)
	a.viewIdeaDraft(c)
	a.viewIdeaDelete(c)
}

func (a *App) viewIdeaDelete(c *ui.Context) {
	s := &a.ideaInbox
	entry := s.deleteTarget
	if entry == nil {
		return
	}
	if macConfirmSheet(c, &s.deleteOpen, a.t("idea.delete"),
		a.tf("idea.deletePrompt", a.fallbackTitle(entry.Title)), a.t("common.cancel"), a.t("common.delete"), true, a.pal) {
		if !a.runIdeaAction("view.action", ideainbox.Request{Action: "delete-idea", IdeaID: entry.ID, Offset: s.data.Offset}) {
			a.setError(a.t("idea.deleteFailed"))
		}
	}
	if !s.deleteOpen {
		s.deleteTarget = nil
	}
}

func (a *App) viewIdeaCapture(c *ui.Context) {
	s, pal := &a.ideaInbox, a.pal
	if !s.captureOpen {
		return
	}
	linkMode := s.captureMode == 1 && s.completeIdea == ""
	primary := a.t("idea.save")
	if linkMode {
		primary = a.t("idea.fetch")
	}
	if macSheet(c, &s.captureOpen, macSheetProps{
		Title: a.t("idea.capture"), Width: 460, PrimaryText: primary,
		CancelText: a.t("common.cancel"), CloseTooltip: a.t("common.close"),
	}, pal, func() {
		if s.completeIdea == "" {
			macSegmented(c, "idea-capture-mode", &s.captureMode, []string{a.t("idea.note"), a.t("idea.link")}, pal)
		}
		if linkMode {
			ui.TextInput(c.Key("idea-url"), &s.captureURL).Label(a.t("idea.link")).Placeholder("https://").AutoFocus().AlignSelf(ui.Stretch)
		} else {
			ui.TextArea(c.Key("idea-text"), &s.captureText).Label(a.t("idea.note")).Lines(5, 10).AlignSelf(ui.Stretch)
		}
		if s.validation != "" {
			ui.Text(c, a.t(s.validation)).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		s.validation = ""
		request := ideainbox.Request{Action: "add-idea", Text: strings.TrimSpace(s.captureText), IdeaID: s.completeIdea}
		method := "view.action"
		if linkMode {
			method = "task.run"
			request = ideainbox.Request{Action: "capture-link", URL: strings.TrimSpace(s.captureURL)}
			if _, err := appplugin.ArticleURL(request.URL); err != nil {
				s.validation = "idea.invalidURL"
				return
			}
		} else if request.Text == "" || len(request.Text) > ideainbox.MaxTextSize {
			s.validation = "idea.invalidNote"
			return
		}
		if !a.runIdeaAction(method, request) {
			s.validation = "idea.working"
			return
		}
		if linkMode {
			s.captureOpen = false
		}
	}
}

func (a *App) viewIdeaDraft(c *ui.Context) {
	s, pal := &a.ideaInbox, a.pal
	entry := s.data.Selected
	if !s.draftOpen || entry == nil {
		return
	}
	markdown := entry.Text
	if entry.SourceURL != "" {
		angle := a.t("idea.anglePrompt")
		var excerpt string
		if entry.OwnText {
			angle = entry.Text
		} else if entry.Text != "" {
			firstParagraph, _, _ := strings.Cut(entry.Text, "\n\n")
			runes := []rune(firstParagraph)
			quote := string(runes[:min(len(runes), 240)])
			if len(runes) > 240 {
				quote += "…"
			}
			escape := strings.NewReplacer("\\", "\\\\", "<", "&lt;", ">", "&gt;", "&", "&amp;", "[", "\\[", "]", "\\]")
			excerpt = "\n\n> " + escape.Replace(strings.Join(strings.Fields(quote), " "))
		}
		source := strings.NewReplacer("<", "%3C", ">", "%3E", " ", "%20").Replace(entry.SourceURL)
		markdown = fmt.Sprintf("## %s\n\n%s\n\n## %s\n\n- \n\n## %s\n\n<%s>%s\n",
			a.t("idea.angle"), angle, a.t("idea.outline"), a.t("idea.source"), source, excerpt)
	}
	primary := ""
	if s.draftSiteID != "" && s.pending == nil {
		primary = a.t("idea.saveDraft")
	}
	if macSheet(c, &s.draftOpen, macSheetProps{
		Title: a.t("idea.write"), Width: 520, PrimaryText: primary,
		CancelText: a.t("common.cancel"), CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Text(c, a.t("idea.targetSite")).Font(macPlanetFont).FontSize(12).TextColor(pal.secondary)
		if s.draftSiteID == "" {
			ui.Text(c, a.t("idea.noSites")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
		}
		ui.Scroll(c.Key("idea-sites")).Height(100).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Gap(4).AlignSelf(ui.Stretch).Children(func() {
				for _, site := range a.sites {
					if site.Archived {
						continue
					}
					bg := pal.subtle
					if s.draftSiteID == site.ID {
						bg = pal.selection
					}
					if interactiveRow(c, "idea-draft-site-"+site.ID, a.fallbackTitle(site.Name), bg, pal.hover, pal.active).
						Radius(6).Padding(8).Children(func() {
						ui.Text(c, a.fallbackTitle(site.Name)).Font(macPlanetFont).TextColor(pal.ink)
					}).Clicked() {
						s.draftSiteID = site.ID
					}
				}
			})
		})
		ui.Text(c, entry.Title).Font(macPlanetFont).FontSize(15).FontWeight(600).TextColor(pal.ink)
		ui.Scroll(c.Key("idea-draft-preview")).Height(140).AlignSelf(ui.Stretch).Children(func() {
			ui.Text(c, markdown).Font(macPlanetFont).FontSize(13).TextColor(pal.secondary).AlignSelf(ui.Stretch)
		})
	}) {
		if a.runIdeaAction("view.action", ideainbox.Request{
			Action: "write-draft", IdeaID: entry.ID, Offset: s.data.Offset,
			Draft: ideainbox.Draft{IdeaID: entry.ID, SiteID: s.draftSiteID, Title: entry.Title, Markdown: markdown},
		}) {
			s.draftOpen = false
		}
	}
}
