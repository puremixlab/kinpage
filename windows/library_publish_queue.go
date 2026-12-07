package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"slices"
	"strings"
	"time"

	"windows/internal/publicgateway"
	"windows/internal/publisher"
	"windows/internal/services"
	"windows/internal/store"
)

const hostingVerificationWindow = 3 * time.Minute

func (l *Library) EnqueueSitePublication(siteID, articleID string) (store.PublishTask, error) {
	lib, err := l.open()
	if err != nil {
		return store.PublishTask{}, err
	}
	task, err := lib.AcceptDesktopPublication(siteID, articleID)
	if err == nil {
		l.wakePublications()
	}
	return task, err
}

func (l *Library) PublicationJobs() ([]store.PublishJob, error) {
	lib, err := l.open()
	if err != nil {
		return nil, err
	}
	return lib.PublishJobs(), nil
}

func (l *Library) wakePublications() {
	select {
	case l.publicationWake <- struct{}{}:
	default:
	}
	if l.publicationChanged != nil {
		l.publicationChanged()
	}
}

func (l *Library) publishSiteAndWait(ctx context.Context, siteID string) error {
	task, err := l.EnqueueSitePublication(siteID, "")
	if err != nil {
		return err
	}
	lib, err := l.open()
	if err != nil {
		return err
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		job, ok := lib.PublishJob(task.TaskID)
		if !ok {
			return store.ErrPublishJobChanged
		}
		switch job.Task.Status {
		case store.PublishCompleted, store.PublishVerifying:
			return nil
		case store.PublishFailed:
			if job.Task.Failure.Code == "kinpin_verification_timeout" {
				return nil
			}
			return errors.New(job.Task.Failure.Message)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

type publicationQueue struct {
	lib          *store.Store
	publish      func(context.Context, store.PublishJob) (publisher.Result, error)
	kinpinStatus func(context.Context, string) (services.KinpinSite, error)
	gateway      func() string
	changed      func()
	verifyEvery  time.Duration
}

func (l *Library) runPublicationQueue(ctx context.Context) {
	lib, err := l.open()
	if err != nil {
		log.Printf("open publish queue: %v", err)
		return
	}
	queue := publicationQueue{
		lib: lib,
		publish: func(ctx context.Context, job store.PublishJob) (publisher.Result, error) {
			return l.publishSite(ctx, job.Task.SiteID, &job)
		},
		kinpinStatus: l.kinpinStatus,
		gateway:      l.selectedPublicGateway,
		changed:      l.publicationChanged,
		verifyEvery:  2 * time.Second,
	}
	queue.run(ctx, l.publicationWake)
}

func (q publicationQueue) run(ctx context.Context, wake <-chan struct{}) {
	for ctx.Err() == nil {
		job, ok := q.lib.NextPublishJob()
		if !ok {
			select {
			case <-ctx.Done():
				return
			case <-wake:
			}
			continue
		}
		if err := q.advance(ctx, &job); err != nil && ctx.Err() == nil {
			log.Printf("update publish task %s: %v", job.Task.TaskID, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}

func (q publicationQueue) save(job *store.PublishJob) error {
	if err := q.lib.UpdatePublishJob(job); err != nil {
		return err
	}
	if q.changed != nil {
		q.changed()
	}
	return nil
}

func (q publicationQueue) advance(ctx context.Context, job *store.PublishJob) error {
	if job.Task.Status == store.PublishVerifying {
		return q.verifyHosting(ctx, job)
	}
	if job.Task.Status != store.PublishPublishing || job.Stage != int32(publisher.StagePreparing) {
		job.Task.Status, job.Stage = store.PublishPublishing, int32(publisher.StagePreparing)
		if err := q.save(job); err != nil {
			return err
		}
	}
	reportCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var progressErr error
	reportCtx = publisher.WithStageReporter(reportCtx, func(stage publisher.PublishStage) {
		if reportCtx.Err() != nil || int32(stage) == job.Stage {
			return
		}
		job.Stage = int32(stage)
		if progressErr = q.save(job); progressErr != nil {
			cancel()
		}
	})
	result, publishErr := q.publish(reportCtx, *job)
	if ctx.Err() != nil && publishErr != nil {
		return ctx.Err()
	}
	if progressErr != nil {
		return progressErr
	}
	job.ArticlePath = result.ArticlePath
	job.Task.Result = q.output(result)
	// A previous Kinpin snapshot can be present while the new one is still pending.
	result.KinpinHasCurrent = false
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	job.NativeResult = raw
	if publishErr != nil {
		code := "publish_failed"
		switch {
		case errors.Is(publishErr, store.ErrPublishConflict):
			code = "article_conflict"
		case errors.Is(publishErr, store.ErrPublishSiteUnavailable):
			code = "site_unavailable"
		}
		return q.fail(job, code, publishErr.Error())
	}
	if result.CID == "" && !slices.ContainsFunc(result.Deployments, func(d publisher.DeploymentResult) bool {
		return d.Error == ""
	}) {
		message := result.PinnableWarning
		if message == "" {
			message = "站点没有成功的发布目标"
			for _, target := range result.Deployments {
				if target.Error != "" {
					message = target.Error
					break
				}
			}
		}
		return q.fail(job, "publish_failed", message)
	}
	if result.KinpinConfigured && result.CID != "" {
		job.Task.Status = store.PublishVerifying
		job.VerifyUntil = time.Now().Add(hostingVerificationWindow).UnixMilli()
		return q.save(job)
	}
	job.Task.Status = store.PublishCompleted
	return q.save(job)
}

func (q publicationQueue) output(result publisher.Result) *store.PublishOutput {
	link := q.publicArticleURL(store.Site{IPNS: result.IPNS, LastPublishedCID: result.CID}, result.ArticlePath)
	for _, target := range result.Deployments {
		if link == "" && target.Error == "" {
			link = httpsArticleURL(target.URL, result.ArticlePath)
		}
	}
	if result.CID == "" && link == "" {
		return nil
	}
	return &store.PublishOutput{CID: result.CID, ArticleURL: link}
}

func (q publicationQueue) publicArticleURL(site store.Site, path string) string {
	gateway := publicgateway.Default
	if q.gateway != nil {
		gateway = q.gateway()
	}
	return httpsArticleURL(publicgateway.SiteURL(gateway, site), path)
}

func httpsArticleURL(base, path string) string {
	u, err := url.Parse(base)
	if err != nil || path == "" || u.Scheme != "https" || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	return strings.TrimRight(u.String(), "/") + "/" + path
}

func (q publicationQueue) fail(job *store.PublishJob, code, message string) error {
	if runes := []rune(message); len(runes) > 800 {
		message = string(runes[:800])
	}
	job.Task.Status = store.PublishFailed
	job.Task.Failure = &store.PublishFailure{Code: code, Message: message}
	return q.save(job)
}

func (q publicationQueue) verifyHosting(ctx context.Context, job *store.PublishJob) error {
	if job.Task.Result == nil || job.Task.Result.CID == "" {
		return q.fail(job, "kinpin_verification_failed", "发布记录缺少可核验的站点 CID")
	}
	verifyCtx, cancel := context.WithDeadline(ctx, time.UnixMilli(job.VerifyUntil))
	defer cancel()
	every := q.verifyEvery
	if every <= 0 {
		every = 2 * time.Second
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	cid := job.Task.Result.CID
	var detail string
	for verifyCtx.Err() == nil {
		site, err := q.kinpinStatus(verifyCtx, job.Task.SiteID)
		if err != nil {
			detail = err.Error()
		} else if services.KinpinSiteMatchesCID(site, cid) {
			if at, err := time.Parse(time.RFC3339Nano, site.Current.VerifiedAt); err == nil {
				return q.confirmHosting(job, site, at)
			}
			detail = "Kinpin 尚未提供该快照的核验时间"
		} else {
			detail = site.LastError
		}
		select {
		case <-verifyCtx.Done():
		case <-ticker.C:
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	message := "Kinpin 未在等待时间内核验本次发布"
	if detail != "" {
		message += "（" + detail + "）"
	}
	return q.fail(job, "kinpin_verification_timeout", message)
}

func (q publicationQueue) confirmHosting(job *store.PublishJob, site services.KinpinSite, verifiedAt time.Time) error {
	var result publisher.Result
	if err := json.Unmarshal(job.NativeResult, &result); err != nil {
		return err
	}
	job.Task.Result.Hosted = &store.HostedPublication{CID: job.Task.Result.CID, VerifiedAt: verifiedAt.UnixMilli()}
	link := q.publicArticleURL(store.Site{IPNS: result.IPNS}, job.ArticlePath)
	if link == "" {
		link = httpsArticleURL(site.URL, job.ArticlePath)
	}
	if link == "" {
		link = httpsArticleURL(site.Current.URL, job.ArticlePath)
	}
	if link != "" {
		job.Task.Result.ArticleURL = link
	}
	result.KinpinHasCurrent = true
	result.KinpinStatus = site.Status
	if site.URL != "" {
		result.KinpinURL = site.URL
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	job.NativeResult = raw
	job.Task.Status = store.PublishCompleted
	return q.save(job)
}
