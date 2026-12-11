package appplugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

type Callback func(context.Context, Message) (any, error)

// Runner serializes invocations for a registered plugin and starts an isolated
// child process for each invocation. The plugin's data lives across calls.
type Runner struct {
	manifest   Manifest
	executable string
	args       []string
	gate       chan struct{}
}

func NewRunner(manifest Manifest, executable string, args ...string) *Runner {
	return &Runner{manifest: manifest, executable: executable, args: slices.Clone(args), gate: make(chan struct{}, 1)}
}

func (r *Runner) Call(parent context.Context, method string, input, output any, callback Callback) error {
	select {
	case r.gate <- struct{}{}:
		defer func() { <-r.gate }()
	case <-parent.Done():
		return parent.Err()
	}
	ctx, cancel := context.WithTimeout(parent, 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.executable, r.args...)
	cmd.Env = []string{}
	for _, key := range []string{"SYSTEMROOT", "WINDIR", "TEMP", "TMP", "TMPDIR"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer stdout.Close()
	stop, err := startProcess(cmd)
	if err != nil {
		return fmt.Errorf("start plugin: %w", err)
	}
	defer func() {
		stop()
		_ = cmd.Wait()
	}()
	stopOnCancel := context.AfterFunc(ctx, stop)
	defer stopOnCancel()

	pipe := NewPipe(stdout, stdin)
	if err := pipe.Write(r.manifest.Handshake("hello"), nil); err != nil {
		return err
	}
	ready, err := pipe.Read()
	if err != nil {
		return ctxOrError(ctx, err)
	}
	if !r.manifest.Accepts(ready, "ready") {
		return errors.New("plugin handshake failed")
	}
	const requestID = "host-1"
	if err := pipe.Write(Message{Type: "request", RequestID: requestID, Method: method}, input); err != nil {
		return err
	}
	for callbacks := 0; ; callbacks++ {
		msg, err := pipe.Read()
		if err != nil {
			return ctxOrError(ctx, err)
		}
		if msg.Type == "result" && msg.RequestID == requestID {
			if msg.Status != "ok" {
				return errors.New(msg.Error)
			}
			return json.Unmarshal(msg.Payload, output)
		}
		if msg.Type != "request" || !strings.HasPrefix(msg.RequestID, "svc-") {
			return errors.New("unexpected plugin message")
		}
		if callbacks >= 8 {
			return errors.New("plugin callback limit exceeded")
		}
		var payload any
		if callback != nil && slices.Contains(r.manifest.Permissions, msg.Method) {
			payload, err = callback(ctx, msg)
		} else {
			err = errors.New("plugin permission denied")
		}
		if err := pipe.Reply(msg, payload, err); err != nil {
			return err
		}
	}
}

func ctxOrError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}
