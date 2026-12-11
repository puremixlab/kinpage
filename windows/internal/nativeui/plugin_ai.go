package nativeui

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/services"
)

const aiAssistantPluginID = "kinpage.ai-assistant"

func (a *App) registerAIAssistantPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: aiAssistantPluginID, title: "nav.aiAssistant", description: "plugins.aiDesc",
		icon: lucide.Sparkles, rail: pluginRailTools,
		open:      func() { a.openToolsModal(toolsTabAI) },
		stop:      a.stopAIAssistant,
		configure: a.openAIConfigSheet,
		dialogs:   a.viewToolsAIConfigSheet,
		modalOpen: func() bool {
			return a.toolsModal.open && a.toolsModal.tab == toolsTabAI
		},
		settings: &nativePluginSettings{
			tab: toolsTabAI, targetID: "global-ai-service",
			keywords: []string{"ai", "llm", "model", "openai", "ollama", "token", "模型", "助手", "智能", "服务地址", "服務位址"},
			view:     a.viewToolsAI, refresh: a.refreshAISettings,
		},
	})
}

func (a *App) stopAIAssistant() {
	a.toolsModal.aiModalOpen = false
	a.toolsModal.aiToken = ""
}

func (a *App) refreshAISettings() {
	if cfg, err := a.backend.AIConfig(); err == nil {
		m := &a.toolsModal
		m.aiSavedBaseURL = cfg.BaseURL
		m.aiSavedModel = cfg.Model
		m.aiBaseURL = cfg.BaseURL
		m.aiModel = cfg.Model
	}
}

func (a *App) openAIConfigSheet() {
	if !a.pluginEnabledByID(aiAssistantPluginID) || a.backend == nil {
		return
	}
	m := &a.toolsModal
	m.aiBaseURL = m.aiSavedBaseURL
	m.aiModel = m.aiSavedModel
	m.aiToken = ""
	m.err = ""
	m.aiModalOpen = true
}

func (a *App) probeAIService(baseURL string) {
	if !a.pluginEnabledByID(aiAssistantPluginID) || a.backend == nil {
		return
	}
	m := &a.toolsModal
	if res, err := a.backend.ProbeAI(strings.TrimSpace(baseURL)); err != nil {
		m.aiProbeErr = err.Error()
		m.aiProbeMsg = ""
		m.err = err.Error()
	} else {
		m.aiProbe = res
		m.aiProbeErr = ""
		m.err = ""
		if len(res.Models) == 0 {
			m.aiProbeMsg = a.t("tools.ai.probeZero")
		} else {
			m.aiProbeMsg = a.tf("tools.ai.probeDone", len(res.Models))
		}
		m.msg = m.aiProbeMsg
		if m.aiModel == "" && len(res.Models) > 0 {
			m.aiModel = res.Models[0]
		}
	}
}

func (a *App) viewToolsAI(c *ui.Context) {
	pal := a.pal
	m := &a.toolsModal
	configured := strings.TrimSpace(m.aiSavedBaseURL) != "" || strings.TrimSpace(m.aiSavedModel) != ""

	if !configured {
		if settingsEmptyState(c, "ai-empty-add", lucide.Sparkles(), a.t("settings.ai.emptyDesc"), a.t("tools.ai.configureBtn"), pal) {
			a.openAIConfigSheet()
		}
		return
	}

	// Configured AI summary card (saved config separated from live connection test).
	macHighlightCard(c, pal, m.highlightID == "global-ai-service", func() {
		ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
					ui.Box(c).Size(7, 7).Radius(4).Background(pal.green).Shrink(0)
					title := m.aiSavedModel
					if title == "" {
						title = a.t("nav.aiAssistant")
					}
					ui.Text(c, title).Font(macPlanetFont).FontSize(13.5).FontWeight(600).TextColor(pal.prefsInk)
					ui.Box(c).Padding(1, 6, 1, 6).Radius(4).Background(pal.hover).Children(func() {
						ui.Text(c, a.t("tools.ai.savedTag")).Font(macPlanetFont).FontSize(10.5).TextColor(pal.prefsSecondary).NoWrap()
					})
				})
				if m.aiSavedBaseURL != "" {
					ui.Text(c, m.aiSavedBaseURL).Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsMuted).MaxLines(1).Ellipsis("…")
				}
				if m.aiProbeErr != "" {
					ui.Text(c, m.aiProbeErr).Font(macPlanetFont).FontSize(11.5).TextColor(pal.danger)
				} else if m.aiProbeMsg != "" {
					ui.Text(c, m.aiProbeMsg).Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsSecondary)
				}
			})
			ui.Row(c).Gap(6).Shrink(0).Children(func() {
				if macSecondaryButton(c, "ai-test-conn", a.t("tools.ai.testBtn"), pal) {
					a.probeAIService(m.aiSavedBaseURL)
				}
				if len(m.aiHistory) > 0 {
					if macSecondaryButton(c, "ai-clear", a.t("tools.ai.clearChat"), pal) {
						m.aiHistory = nil
					}
				}
				if macSecondaryButton(c, "ai-edit-btn", a.t("common.edit"), pal) {
					a.openAIConfigSheet()
				}
			})
		})
	})

	// Conversation card clearly separated from configuration above.
	macInsetCard(c, pal, func() {
		ui.Text(c, a.t("tools.ai.chatTitle")).Font(macPlanetFont).FontSize(12.5).FontWeight(600).TextColor(pal.prefsInk)
		for i, msg := range m.aiHistory {
			roleLabel := a.t("tools.ai.roleUser")
			bg := pal.prefsCanvas
			if msg.Role == "assistant" {
				roleLabel = a.t("nav.aiAssistant")
				bg = pal.prefsCard
			}
			ui.Column(c.Key(fmt.Sprintf("ai-msg-%d", i))).Padding(12).Gap(4).Background(bg).Border(0.5, pal.prefsCardBorder).Radius(8).AlignSelf(ui.Stretch).Children(func() {
				ui.Text(c, roleLabel).Font(macPlanetFont).FontWeight(600).FontSize(11).TextColor(pal.prefsMuted)
				if msg.Role == "assistant" {
					markdown.View(c, msg.Content, &a.markdownOpts)
				} else {
					ui.Text(c, msg.Content).Font(macPlanetFont).FontSize(13).TextColor(pal.prefsInk)
				}
			})
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).AlignSelf(ui.Stretch).Children(func() {
			if ui.TextInput(c.Key("ai-prompt"), &m.aiPrompt).Placeholder(a.t("tools.ai.promptPlaceholder")).Grow(1).Submitted() {
				a.sendAIPrompt()
			}
			if macSecondaryButton(c, "ai-send", a.t("tools.ai.sendBtn"), pal) {
				a.sendAIPrompt()
			}
		})
	})
}

func (a *App) viewToolsAIConfigSheet(c *ui.Context) {
	if !a.toolsModal.open {
		return
	}
	pal := a.pal
	m := &a.toolsModal
	if macSheet(c, &m.aiModalOpen, macSheetProps{
		Title:        a.t("settings.ai.modalTitle"),
		Width:        500,
		PrimaryText:  a.t("tools.ai.saveBtn"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			ui.Row(c).Gap(12).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, "Base URL", "", pal, func() {
						ui.TextInput(c.Key("ai-url"), &m.aiBaseURL).Placeholder("http://127.0.0.1:11434/v1").AlignSelf(ui.Stretch)
					})
				})
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, a.t("tools.ai.modelField"), "", pal, func() {
						ui.TextInput(c.Key("ai-model"), &m.aiModel).Placeholder("llama3 / qwen2.5").AlignSelf(ui.Stretch)
					})
				})
			})
			macField(c, "API Key", "", pal, func() {
				ui.TextInput(c.Key("ai-tok"), &m.aiToken).Password().Placeholder(a.t("tools.ai.apiKeyPlaceholder")).AlignSelf(ui.Stretch)
			})
			ui.Row(c).Gap(8).Wrap().Children(func() {
				if macSecondaryButton(c, "ai-probe", a.t("tools.ai.probeBtn"), pal) {
					a.probeAIService(m.aiBaseURL)
				}
			})
			if len(m.aiProbe.Models) > 0 {
				ui.Row(c).Gap(6).Wrap().Children(func() {
					for i, mdl := range m.aiProbe.Models {
						if i >= 6 {
							break
						}
						name := mdl
						if macSecondaryButton(c, "ai-mdl-"+name, name, pal) {
							m.aiModel = name
						}
					}
				})
			}
		})
		if m.err != "" {
			ui.Text(c, m.err).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		} else if m.aiProbeMsg != "" {
			ui.Text(c, m.aiProbeMsg).Font(macPlanetFont).FontSize(12).TextColor(pal.prefsSecondary)
		}
	}) {
		cfg, err := a.backend.ConfigureAI(strings.TrimSpace(m.aiBaseURL), strings.TrimSpace(m.aiModel), strings.TrimSpace(m.aiToken))
		if err != nil {
			m.err = err.Error()
			return
		}
		m.aiSavedBaseURL = cfg.BaseURL
		m.aiSavedModel = cfg.Model
		m.aiBaseURL = cfg.BaseURL
		m.aiModel = cfg.Model
		m.aiToken = ""
		m.aiProbeErr = ""
		m.err = ""
		m.msg = a.t("tools.ai.savedMsg")
		m.aiModalOpen = false
	}
}

func (a *App) sendAIPrompt() {
	if !a.pluginEnabledByID(aiAssistantPluginID) || a.backend == nil {
		return
	}
	m := &a.toolsModal
	prompt := strings.TrimSpace(m.aiPrompt)
	if prompt == "" {
		return
	}
	ctxTitle, ctxBody := "", ""
	if a.editing {
		ctxTitle, ctxBody = a.editorTitle, a.editorBuffer.String()
	} else if art := a.currentArticle(); art != nil {
		ctxTitle, ctxBody = art.Title, art.Content
	}
	histJSON, _ := json.Marshal(m.aiHistory)
	reply, err := a.backend.AskAI(prompt, ctxTitle, ctxBody, string(histJSON))
	if err != nil {
		m.err = err.Error()
		return
	}
	m.err = ""
	m.aiPrompt = ""
	m.aiHistory = append(m.aiHistory,
		services.AIChatMessage{Role: "user", Content: prompt},
		services.AIChatMessage{Role: "assistant", Content: reply},
	)
}
