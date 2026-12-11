package ideainbox

import (
	"context"
	"encoding/json"
	"errors"

	"windows/internal/appplugin"
)

type Client struct {
	Runner    *appplugin.Runner
	SaveDraft func(Draft) (DraftRef, error)
}

func (c *Client) Call(ctx context.Context, method string, request Request) (Result, error) {
	var result Result
	var saved *DraftRef
	var saveErr error
	err := c.Runner.Call(ctx, method, request, &result, func(ctx context.Context, msg appplugin.Message) (any, error) {
		switch msg.Method {
		case "web.fetchArticle":
			var received string
			if method != "task.run" || request.Action != "capture-link" || json.Unmarshal(msg.Payload, &received) != nil {
				return nil, errors.New("plugin permission denied")
			}
			submitted, err := appplugin.ArticleURL(request.URL)
			if err != nil || submitted != received {
				return nil, errors.New("plugin URL does not match user input")
			}
			return appplugin.FetchArticle(ctx, submitted)
		case "drafts.create":
			var received Draft
			if method != "view.action" || request.Action != "write-draft" || c.SaveDraft == nil ||
				json.Unmarshal(msg.Payload, &received) != nil || received != request.Draft || ctx.Err() != nil {
				return nil, errors.New("plugin draft does not match approved action")
			}
			ref, err := c.SaveDraft(received)
			saveErr = err
			if err == nil {
				saved = &ref
			}
			return ref, err
		default:
			return nil, errors.New("plugin permission denied")
		}
	})
	// A committed draft is authoritative even if the plugin loses its reply.
	result.Draft = saved
	if saved != nil {
		return result, nil
	}
	if saveErr != nil {
		return result, saveErr
	}
	return result, err
}
