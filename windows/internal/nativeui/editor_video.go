package nativeui

import (
	"context"

	"windows/internal/store"
)

type videoCompressionResult struct {
	name, label string
	err         error
}

func (a *App) compressDraftVideo(name, preset, label string) {
	if a.videoCompression != nil {
		return
	}
	ctx, invalidate := a.taskContext(), a.invalidateWindow
	backend, siteID, draftID := a.backend, a.selectedSiteID, a.activeDraftID
	done := make(chan videoCompressionResult, 1)
	a.videoCompression = done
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
		done <- videoCompressionResult{name, label, err}
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
}

func (a *App) finishVideoCompression() {
	select {
	case result := <-a.videoCompression:
		a.videoCompression = nil
		if result.err != nil {
			a.setError(a.tf("status.compressErr", result.err.Error()))
		} else {
			a.setStatus(a.tf("status.compressDone", result.name, result.label))
		}
	default:
	}
}
