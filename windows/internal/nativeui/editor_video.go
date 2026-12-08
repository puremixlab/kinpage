package nativeui

import (
	"context"
	"strings"

	"windows/internal/store"
)

type videoCompressionTask struct {
	siteID, draftID string
	name, label     string
	cancel          context.CancelFunc
	done            chan error
}

func (a *App) compressDraftVideo(name, preset, label string) {
	if a.videoCompression != nil {
		return
	}
	ctx, cancel := context.WithCancel(a.taskContext())
	invalidate := a.invalidateWindow
	backend, siteID, draftID := a.backend, a.selectedSiteID, a.activeDraftID
	task := &videoCompressionTask{
		siteID: siteID, draftID: draftID, name: name, label: label,
		cancel: cancel, done: make(chan error, 1),
	}
	a.videoCompression = task
	a.setInfoStatus(a.tf("status.compressWorking", name))
	go func() {
		var err error
		if cancellable, ok := backend.(interface {
			CompressDraftVideoContext(context.Context, string, string, string, string) (store.Draft, error)
		}); ok {
			_, err = cancellable.CompressDraftVideoContext(ctx, siteID, draftID, name, preset)
		} else {
			_, err = backend.CompressDraftVideo(siteID, draftID, name, preset)
		}
		task.done <- err
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
}

func (a *App) cancelVideoCompression() {
	if task := a.videoCompression; task != nil {
		task.cancel()
		a.videoCompression = nil
	}
}

func (a *App) cancelDraftVideoCompression(siteID, draftID, name string) {
	task := a.videoCompression
	if task != nil && task.siteID == siteID && task.draftID == draftID &&
		(name == "" || strings.EqualFold(task.name, name)) {
		a.cancelVideoCompression()
	}
}

func (a *App) finishVideoCompression() {
	task := a.videoCompression
	if task == nil {
		return
	}
	select {
	case err := <-task.done:
		a.cancelVideoCompression()
		if err != nil {
			a.setError(a.tf("status.compressErr", err.Error()))
		} else {
			a.setStatus(a.tf("status.compressDone", task.name, task.label))
		}
	default:
	}
}
