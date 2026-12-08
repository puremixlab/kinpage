package ipfs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func addDirectoryRPC(parent context.Context, api, source string) (string, error) {
	source, err := filepath.Abs(source)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
	defer cancel()
	reader, writer := io.Pipe()
	defer reader.Close()
	form := multipart.NewWriter(writer)
	sent := make(chan error, 1)
	go func() {
		err := writeIPFSMultipart(source, form)
		if err == nil {
			err = form.Close()
		}
		_ = writer.CloseWithError(err)
		sent <- err
	}()

	query := url.Values{"recursive": {"true"}, "quieter": {"true"}}
	response, err := openRPC(ctx, api, "/api/v0/add?"+query.Encode(), reader, form.FormDataContentType())
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(response.Body, 64<<20))
	var rootCID string
	for {
		var event struct{ Name, Hash string }
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return "", err
		}
		if event.Name == filepath.Base(source) && event.Hash != "" {
			rootCID = event.Hash
		}
	}
	if err := rpcStreamError(response); err != nil {
		return "", err
	}
	select {
	case err := <-sent:
		if err != nil {
			return "", err
		}
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if !safeName.MatchString(rootCID) {
		return "", errors.New("Kubo 未返回根 CID")
	}
	return rootCID, nil
}

func writeIPFSMultipart(source string, form *multipart.Writer) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if path != source && (strings.HasPrefix(entry.Name(), ".") || hiddenFileAttribute(path)) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(filepath.Dir(source), path)
		if err != nil {
			return err
		}
		attrs := url.Values{"mode": {"0" + strconv.FormatUint(uint64(info.Mode()), 8)}}
		if mtime := info.ModTime(); !mtime.IsZero() {
			attrs.Set("mtime", strconv.FormatInt(mtime.Unix(), 10))
			attrs.Set("mtime-nsecs", strconv.Itoa(mtime.Nanosecond()))
		}
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file?%s"; filename="%s"`, attrs.Encode(), url.QueryEscape(filepath.ToSlash(relative))))
		header.Set("Abspath-Encoded", url.QueryEscape(path))
		switch {
		case info.IsDir():
			header.Set("Content-Type", "application/x-directory")
			_, err := form.CreatePart(header)
			return err
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			header.Set("Content-Type", "application/symlink")
			part, err := form.CreatePart(header)
			if err != nil {
				return err
			}
			_, err = io.WriteString(part, target)
			return err
		case info.Mode().IsRegular():
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()
			header.Set("Content-Type", "application/octet-stream")
			part, err := form.CreatePart(header)
			if err != nil {
				return err
			}
			_, err = io.Copy(part, file)
			return err
		default:
			return fmt.Errorf("无法添加特殊文件: %s", path)
		}
	})
}
