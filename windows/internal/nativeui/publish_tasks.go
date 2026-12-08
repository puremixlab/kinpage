package nativeui

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/publisher"
	"windows/internal/store"
)

type publishHistoryState struct {
	open   bool
	taskID string
}

func (a *App) publishInProgress(siteID string) bool {
	active, queued, _ := a.sitePublishStatus(siteID)
	return active || queued
}

func (a *App) publishStageLabel(stage publisher.PublishStage) string {
	switch stage {
	case publisher.StagePublishingIPNS:
		return a.t("publish.stage.ipns")
	case publisher.StageSyncingServices:
		return a.t("publish.stage.syncing")
	case publisher.StageDeploying:
		return a.t("publish.stage.deploying")
	default:
		return a.t("publish.stage.preparing")
	}
}

func (a *App) publishJobLabel(job store.PublishJob) string {
	switch job.Task.Status {
	case store.PublishAccepted:
		return a.t("publish.stage.queued")
	case store.PublishVerifying:
		return a.t("publish.stage.verifying")
	case store.PublishCompleted:
		return a.t("publish.stage.completed")
	case store.PublishFailed:
		return a.t("publish.stage.failed")
	default:
		return a.publishStageLabel(publisher.PublishStage(job.Stage))
	}
}

func (a *App) sitePublishStatus(siteID string) (active, queued bool, stageLabel string) {
	for _, job := range a.publicationJobs {
		if job.Task.SiteID == siteID && !job.Task.Status.Done() {
			queued := job.Task.Status == store.PublishAccepted
			return !queued, queued, a.publishJobLabel(job)
		}
	}
	return false, false, ""
}

func (a *App) activeArticlePublishJob(siteID, articleID string) (store.PublishJob, bool) {
	for i := len(a.publicationJobs) - 1; i >= 0; i-- {
		job := a.publicationJobs[i]
		if job.Task.SiteID == siteID && !job.Task.Status.Done() && job.Task.ArticleID == articleID {
			return job, true
		}
	}
	for i := len(a.publicationJobs) - 1; i >= 0; i-- {
		job := a.publicationJobs[i]
		if job.Task.SiteID == siteID && !job.Task.Status.Done() && job.Task.ArticleID == "" {
			return job, true
		}
	}
	return store.PublishJob{}, false
}

type articlePublishState struct {
	published bool
	label     string
	tone      string // "pending", "queued", "publishing", "failed"
}

func (a *App) articlePublishStateFor(site store.Site, art store.Article) articlePublishState {
	published := false
	if art.ContentRevision > 0 {
		published = site.PublishedRevision >= art.ContentRevision
	} else {
		published = site.LastPublishedCID != "" && !site.PublishPending && site.PublishedRevision >= site.ContentRevision
	}
	if published {
		return articlePublishState{published: true}
	}
	if job, ok := a.activeArticlePublishJob(site.ID, art.ID); ok {
		if job.Task.Status == store.PublishAccepted {
			return articlePublishState{label: a.t("list.statusQueued"), tone: "queued"}
		}
		return articlePublishState{label: a.t("list.statusPublishing"), tone: "publishing"}
	}
	for i := len(a.publicationJobs) - 1; i >= 0; i-- {
		job := a.publicationJobs[i]
		if job.Task.SiteID != site.ID {
			continue
		}
		if job.Task.ArticleID != "" && job.Task.ArticleID != art.ID {
			continue
		}
		if job.Task.Status == store.PublishFailed {
			return articlePublishState{label: a.t("list.statusFailed"), tone: "failed"}
		}
		break
	}
	return articlePublishState{label: a.t("list.statusPending"), tone: "pending"}
}

func (a *App) activePublishSummary() (siteID, siteName, stageLabel string, queued int, active bool) {
	for _, job := range a.publicationJobs {
		if job.Task.Status.Done() {
			continue
		}
		if active {
			queued++
		} else {
			siteID, siteName, stageLabel, active = job.Task.SiteID, a.fallbackTitle(job.Task.SiteName), a.publishJobLabel(job), true
		}
	}
	return
}

func (a *App) MarkPublicationJobsDirty() {
	a.publicationsDirty.Store(true)
}

// HasPendingPublications is used by the window's exit action on the UI thread.
func (a *App) HasPendingPublications() bool {
	a.refreshPublicationJobs()
	_, _, _, _, active := a.activePublishSummary()
	return active
}

func (a *App) triggerPublishSite(site store.Site) {
	if !a.publishInProgress(site.ID) {
		a.enqueuePublication(site, "")
	}
}

func (a *App) enqueuePublication(site store.Site, articleID string) {
	if a.backend == nil || a.taskContext().Err() != nil {
		return
	}
	_, _, _, _, wasBusy := a.activePublishSummary()
	task, err := a.backend.EnqueueSitePublication(site.ID, articleID)
	if err != nil {
		a.setError(a.tf("status.publishErr", err.Error()))
		return
	}
	a.MarkPublicationJobsDirty()
	a.refreshPublicationJobs()
	if !task.Status.Done() {
		key := "status.sitePublishing"
		if wasBusy {
			key = "status.sitePublishQueued"
		}
		a.setInfoStatus(a.tf(key, a.fallbackTitle(site.Name)))
	}
}

func (a *App) refreshPublicationJobs() {
	dirty := a.publicationsDirty.Swap(false)
	if a.backend == nil || (a.publicationsLoaded && !dirty) {
		return
	}
	jobs, err := a.backend.PublicationJobs()
	if err != nil {
		return
	}
	// The authoring views need freshly saved articles and site revisions when
	// a task is received or finishes. Intermediate stages only repaint the UI.
	previouslyDone := make(map[string]bool, len(a.publicationJobs))
	for _, job := range a.publicationJobs {
		previouslyDone[job.Task.TaskID] = job.Task.Status.Done()
	}
	refreshAuthoring := a.publicationsLoaded && len(jobs) != len(a.publicationJobs)
	var finished *store.PublishJob
	for _, job := range jobs {
		if a.publicationsLoaded && job.Task.Status.Done() && !previouslyDone[job.Task.TaskID] {
			refreshAuthoring = true
			finished = &job
		}
	}
	a.publicationsLoaded = true
	a.publicationJobs = jobs
	if refreshAuthoring {
		a.Reload()
	}
	a.publicationResults = make(map[string]publishModalState)
	for _, job := range jobs {
		if job.Task.Status.Done() {
			a.publicationResults[job.Task.SiteID] = a.publicationOutcome(job)
		}
	}
	if finished != nil && finished.Task.Source == store.PublishDesktop {
		a.showPublicationOutcome(a.publicationOutcome(*finished))
	}
}

func (a *App) publicationOutcome(job store.PublishJob) publishModalState {
	task := job.Task
	outcome := publishModalState{siteName: a.fallbackTitle(task.SiteName), task: task}
	if len(job.NativeResult) != 0 {
		_ = json.Unmarshal(job.NativeResult, &outcome.result)
	}
	if task.Failure != nil {
		outcome.err = task.Failure.Message
	}
	if site := a.findSiteByID(task.SiteID); site != nil && site.ContentRevision > outcome.result.Revision {
		outcome.result.Pending = true
	}
	return outcome
}

func (a *App) showPublicationOutcome(outcome publishModalState) {
	if outcome.task.ArticleID == "" && a.selectedSiteID == outcome.task.SiteID &&
		a.mode == viewSite && !a.editing && !a.anyModalOpen() {
		outcome.open = true
		a.publishModal = outcome
	}
	switch {
	case outcome.err != "":
		a.setError(a.tf("publishModal.failed", outcome.err))
	case outcome.result.HasWarnings():
		a.setStatus(a.tf("status.sitePublishWarnings", outcome.siteName))
	case outcome.result.Pending:
		a.setStatus(a.tf("status.sitePublishedPending", outcome.siteName))
	default:
		a.setStatus(a.tf("status.sitePublished", outcome.siteName))
	}
}

func (a *App) viewPublishHistoryButton(c *ui.Context, key string) {
	if toolbarIconBtn(c, key, lucide.List(), a.t("publish.tasks")).Clicked() {
		a.publicationHistory = publishHistoryState{open: true}
		a.MarkPublicationJobsDirty()
		a.refreshPublicationJobs()
	}
}

func (a *App) viewPublishHistory(c *ui.Context) {
	state := &a.publicationHistory
	pal := a.pal
	macSheet(c, &state.open, macSheetProps{
		Title: a.t("publish.tasks"), Width: 520, CancelText: a.t("common.close"), CloseTooltip: a.t("common.close"),
	}, pal, func() {
		for _, job := range a.publicationJobs {
			if job.Task.TaskID == state.taskID {
				a.viewPublishTaskDetails(c, job)
				return
			}
		}
		if len(a.publicationJobs) == 0 {
			ui.Text(c, a.t("publish.tasks.empty")).Font(macPlanetFont).FontSize(13).TextColor(pal.muted)
			return
		}
		jobs := slices.Clone(a.publicationJobs)
		slices.Reverse(jobs)
		slices.SortStableFunc(jobs, func(x, y store.PublishJob) int { return cmp.Compare(y.Task.UpdatedAt, x.Task.UpdatedAt) })
		ui.Scroll(c).Height(280).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Gap(6).Children(func() {
				for _, job := range jobs[:min(len(jobs), 50)] {
					title := a.fallbackTitle(job.Task.Title)
					row := interactiveRow(c, "publish-job-"+job.Task.TaskID, title, pal.subtle, pal.hover, pal.active)
					row.Radius(6).Padding(8, 10, 8, 10).Children(func() {
						ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
							ui.Text(c, title).Font(macPlanetFont).FontSize(13).TextColor(pal.ink).MaxLines(1).Ellipsis("…")
							ui.Text(c, job.Task.SiteName+" · "+a.publishJobLabel(job)).Font(macPlanetFont).FontSize(11.5).
								TextColor(pal.muted).MaxLines(1).Ellipsis("…")
						})
					})
					if row.Clicked() {
						state.taskID = job.Task.TaskID
					}
				}
			})
		})
	})
}

func (a *App) viewPublishTaskDetails(c *ui.Context, job store.PublishJob) {
	task, pal := job.Task, a.pal
	if macSecondaryButton(c, "publish-history-back", a.t("publish.tasks.back"), pal) {
		a.publicationHistory.taskID = ""
	}
	ui.Text(c, a.fallbackTitle(task.Title)).Font(macPlanetFont).FontSize(16).FontWeight(600).TextColor(pal.ink)
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, a.t("publish.source."+task.Source)).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
		ui.Text(c, a.publishJobLabel(job)).Font(macPlanetFont).FontSize(12).TextColor(pal.ink)
	})
	a.viewAddressRow(c, "publish-history-task-id", a.t("publish.task.id"), task.TaskID, false, pal)
	if task.Failure != nil {
		ui.Text(c, task.Failure.Message).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
	}
	if task.Result != nil {
		if task.Result.Hosted != nil {
			ui.Text(c, a.t("publish.task.hosted")).Font(macPlanetFont).FontSize(12).TextColor(pal.green)
		}
		if task.Result.ArticleURL != "" {
			a.viewAddressRow(c, "publish-history-article-url", a.t("publish.task.article"), task.Result.ArticleURL, true, pal)
		}
	}
}
