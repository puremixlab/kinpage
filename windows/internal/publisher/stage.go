package publisher

import "context"

// PublishStage describes the current high-level phase of an asynchronous site publish.
type PublishStage int32

const (
	StagePreparing PublishStage = iota
	StagePublishingIPNS
	StageSyncingServices
	StageDeploying
)

type stageReporterKey struct{}

// WithStageReporter attaches a progress callback to ctx so publish backends can
// report coarse stage transitions without changing existing method signatures.
func WithStageReporter(ctx context.Context, report func(PublishStage)) context.Context {
	if ctx == nil || report == nil {
		return ctx
	}
	return context.WithValue(ctx, stageReporterKey{}, report)
}

// ReportStage notifies any stage reporter attached to ctx.
func ReportStage(ctx context.Context, stage PublishStage) {
	if ctx == nil {
		return
	}
	if report, ok := ctx.Value(stageReporterKey{}).(func(PublishStage)); ok && report != nil {
		report(stage)
	}
}
