package localapi

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"windows/internal/attachments"
	"windows/internal/store"
)

const (
	mobilePrefix    = "/v0/mobile/"
	desktopIDHeader = "X-Kinpage-Desktop-Id"
	maxTaskPage     = 50
)

// ServePairedMobile serves the workspace and queue for a device already authenticated by the relay host.
func (srv *Server) ServePairedMobile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	path, ok := strings.CutPrefix(r.URL.Path, mobilePrefix)
	if !ok || strings.HasPrefix(path, "sites/") {
		writeMobileError(w, http.StatusNotFound, "not_found")
		return
	}
	srv.dispatchMobile(w, r)
}

func (srv *Server) dispatchMobile(w http.ResponseWriter, r *http.Request) {
	if srv.backend.OpenStore == nil || srv.backend.WakePublications == nil {
		writeMobileError(w, http.StatusServiceUnavailable, "publishing_unavailable")
		return
	}
	lib, err := srv.backend.OpenStore()
	if err != nil {
		writeMobileError(w, http.StatusInternalServerError, "library_unavailable")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, mobilePrefix)
	if (path == "workspace" || path == "sites") && r.Method == http.MethodGet {
		writeMobileWorkspace(w, lib, path == "sites")
		return
	}
	parts := strings.Split(path, "/")
	if len(parts) == 4 && parts[0] == "sites" && parts[2] == "articles" && r.Method == http.MethodPut {
		srv.legacyMobilePublication(w, r, lib, parts[1], parts[3])
		return
	}
	if parts[0] == "publish-tasks" {
		if !lib.MatchesPublishDesktop(r.Header.Get(desktopIDHeader)) {
			writeMobileError(w, http.StatusPreconditionFailed, "desktop_mismatch")
			return
		}
		switch {
		case len(parts) == 1 && r.Method == http.MethodPost:
			srv.acceptMobilePublication(w, r, lib)
			return
		case len(parts) == 1 && r.Method == http.MethodGet:
			writeMobileTaskList(w, r, lib)
			return
		case len(parts) == 2 && r.Method == http.MethodGet:
			if job, ok := lib.PublishJob(parts[1]); ok {
				writeJSON(w, http.StatusOK, job.Task)
				return
			}
		}
	}
	writeMobileError(w, http.StatusNotFound, "not_found")
}

func writeMobileWorkspace(w http.ResponseWriter, lib *store.Store, legacy bool) {
	id, sites, err := lib.PublishWorkspace()
	if err != nil {
		writeMobileError(w, http.StatusInternalServerError, "library_unavailable")
		return
	}
	if legacy {
		type legacySite struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		publishable := make([]legacySite, 0, len(sites))
		for _, site := range sites {
			if site.CanPublish {
				publishable = append(publishable, legacySite{ID: site.ID, Name: site.Name})
			}
		}
		writeJSON(w, http.StatusOK, publishable)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"desktopId": id, "publishTasksVersion": 1, "publishImagesVersion": 1, "sites": sites})
}

func writeMobileTaskList(w http.ResponseWriter, r *http.Request, lib *store.Store) {
	limit := maxTaskPage
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeMobileError(w, http.StatusUnprocessableEntity, "invalid_limit")
			return
		}
		limit = min(n, maxTaskPage)
	}
	jobs := lib.PublishJobs()
	slices.Reverse(jobs)
	slices.SortStableFunc(jobs, func(a, b store.PublishJob) int {
		return cmp.Compare(b.Task.UpdatedAt, a.Task.UpdatedAt)
	})
	tasks := make([]store.PublishTask, 0, min(limit, len(jobs)))
	for _, job := range jobs[:min(limit, len(jobs))] {
		tasks = append(tasks, job.Task)
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func readMobilePublication(w http.ResponseWriter, r *http.Request) (store.MobilePublishRequest, error) {
	var envelope struct {
		store.MobilePublishRequest
		Content json.RawMessage `json:"content"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || json.Unmarshal(body, &envelope) != nil || len(strings.TrimSpace(envelope.Title)) > 1024 || len(envelope.Content) == 0 {
		return store.MobilePublishRequest{}, store.ErrInvalidPublication
	}
	if envelope.Content[0] == '"' {
		if json.Unmarshal(envelope.Content, &envelope.MobilePublishRequest.Content) == nil {
			return envelope.MobilePublishRequest, nil
		}
	} else if envelope.Content[0] == '{' {
		var content struct {
			Markdown string `json:"markdown"`
			JPEG     []byte `json:"jpeg"`
		}
		if json.Unmarshal(envelope.Content, &content) == nil && len(content.JPEG) > 0 {
			envelope.MobilePublishRequest.Content = content.Markdown
			envelope.Image = content.JPEG
			return envelope.MobilePublishRequest, nil
		}
	}
	return store.MobilePublishRequest{}, store.ErrInvalidPublication
}

func (srv *Server) acceptMobilePublication(w http.ResponseWriter, r *http.Request, lib *store.Store) {
	input, err := readMobilePublication(w, r)
	if err != nil {
		writeAdmissionError(w, err, false)
		return
	}
	task, created, err := lib.AcceptMobilePublicationWithImage(r.Header.Get(desktopIDHeader), r.Header.Get("Idempotency-Key"), input,
		func(article store.Article, name string, data []byte) (func(), error) {
			return attachments.StageMobileImage(lib.Directory(), article, name, data)
		})
	if err != nil {
		writeAdmissionError(w, err, false)
		return
	}
	srv.backend.WakePublications()
	code := http.StatusOK
	if created {
		code = http.StatusAccepted
	}
	writeJSON(w, code, task)
}

func (srv *Server) legacyMobilePublication(w http.ResponseWriter, r *http.Request, lib *store.Store, siteID, articleID string) {
	input, err := readMobilePublication(w, r)
	if err != nil {
		writeAdmissionError(w, err, true)
		return
	}
	id, _, err := lib.PublishWorkspace()
	if err != nil {
		writeMobileError(w, http.StatusInternalServerError, "library_unavailable")
		return
	}
	input.SiteID, input.ArticleID = siteID, articleID
	task, _, err := lib.AcceptMobilePublication(id, articleID, input)
	if err != nil {
		writeAdmissionError(w, err, true)
		return
	}
	srv.backend.WakePublications()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		job, ok := lib.PublishJob(task.TaskID)
		if ok && job.Task.Result != nil && job.Task.Result.CID != "" {
			writeJSON(w, http.StatusOK, map[string]string{"articleId": task.ArticleID, "cid": job.Task.Result.CID})
			return
		}
		if !ok || job.Task.Status.Done() {
			writeMobileError(w, http.StatusBadGateway, "publish_failed")
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

func writeAdmissionError(w http.ResponseWriter, err error, legacy bool) {
	switch {
	case errors.Is(err, store.ErrPublishDesktopMismatch):
		writeMobileError(w, http.StatusPreconditionFailed, "desktop_mismatch")
	case errors.Is(err, store.ErrPublishSiteUnavailable):
		code := http.StatusGone
		if legacy {
			code = http.StatusNotFound
		}
		writeMobileError(w, code, "site_unavailable")
	case errors.Is(err, store.ErrPublishConflict):
		writeMobileError(w, http.StatusConflict, "article_conflict")
	case errors.Is(err, store.ErrInvalidPublication):
		code := http.StatusUnprocessableEntity
		if legacy {
			code = http.StatusBadRequest
		}
		writeMobileError(w, code, "invalid_publication")
	default:
		writeMobileError(w, http.StatusInternalServerError, "article_save_failed")
	}
}

func writeMobileError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
