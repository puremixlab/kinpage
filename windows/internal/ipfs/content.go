package ipfs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
)

func (c *Client) Add(dir string) (string, error) {
	return c.AddContext(context.Background(), dir)
}

func (c *Client) AddContext(ctx context.Context, dir string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var cid string
	err := c.commandAPI(ctx, func(api string) error {
		var err error
		cid, err = addDirectoryRPC(ctx, api, dir)
		return err
	})
	return cid, err
}

// Read fetches a bounded public file without using an HTTP gateway.
func (c *Client) Read(cid, path string) ([]byte, error) {
	return c.ReadContext(context.Background(), cid, path)
}

func (c *Client) ReadContext(parent context.Context, cid, path string) ([]byte, error) {
	if !validContentPath(cid, path) {
		return nil, errors.New("IPFS 内容路径无效")
	}
	var data bytes.Buffer
	if err := c.cat(parent, cid, path, &data, 90*time.Second, 16<<20, "站点元数据超过 16 MB"); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

// Pin stores a full immutable site in the local repository for offline use.
func (c *Client) Pin(cid string) error {
	return c.PinContext(context.Background(), cid)
}

func (c *Client) PinContext(ctx context.Context, cid string) error {
	if !safeName.MatchString(cid) {
		return errors.New("CID 无效")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	query := url.Values{"arg": {"/ipfs/" + cid}, "progress": {"false"}}
	return c.commandAPI(ctx, func(api string) error {
		return postRPCAPIContext(ctx, api, 3*time.Minute, "/api/v0/pin/add?"+query.Encode(), 64<<10, nil)
	})
}

func validContentPath(cid, path string) bool {
	if !safeName.MatchString(cid) || path == "" || strings.Contains(path, `\`) {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, `<>:"|?*`) {
			return false
		}
	}
	return true
}

// CopyContent streams a public IPFS file into an already-open private temporary file.
func (c *Client) CopyContent(cid, path string, out *os.File) error {
	if !validContentPath(cid, path) || out == nil {
		return errors.New("IPFS 内容路径无效")
	}
	return c.cat(context.Background(), cid, path, out, 3*time.Minute, 1<<30, "音频文件超过 1 GiB")
}

func (c *Client) cat(parent context.Context, cid, path string, out io.Writer, timeout time.Duration, limit int64, limitMessage string) error {
	return c.readAPI(parent, func(api string) error {
		ctx, cancel := context.WithTimeout(parent, timeout)
		defer cancel()
		query := url.Values{"arg": {"/ipfs/" + cid + "/" + path}}
		response, err := openRPC(ctx, api, "/api/v0/cat?"+query.Encode(), nil, "")
		if err != nil {
			return err
		}
		defer response.Body.Close()
		n, err := io.Copy(out, io.LimitReader(response.Body, limit+1))
		if n > limit {
			return errors.New(limitMessage)
		}
		return errors.Join(err, rpcStreamError(response))
	})
}
