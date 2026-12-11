package ideainbox

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"windows/internal/appplugin"
)

const (
	ID          = "kinpage.idea-inbox"
	PageSize    = 40
	MaxTextSize = 32 << 10
)

func Manifest() appplugin.Manifest {
	return appplugin.Manifest{ID: ID, Version: "1.0.0", Permissions: []string{"web.fetchArticle", "drafts.create"}}
}

type Entry struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Text      string `json:"text,omitempty"`
	InputURL  string `json:"inputUrl,omitempty"`
	SourceURL string `json:"sourceUrl,omitempty"`
	Author    string `json:"author,omitempty"`
	Status    string `json:"status,omitempty"`
	OwnText   bool   `json:"ownText,omitempty"`
}

type Request struct {
	Action string `json:"action,omitempty"`
	IdeaID string `json:"ideaId,omitempty"`
	Text   string `json:"text,omitempty"`
	URL    string `json:"url,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Draft  Draft  `json:"draft,omitempty"`
}

type Draft struct {
	IdeaID   string `json:"ideaId"`
	SiteID   string `json:"siteId"`
	Title    string `json:"title"`
	Markdown string `json:"markdown"`
}

type DraftRef struct {
	SiteID  string `json:"siteId"`
	DraftID string `json:"draftId"`
}

type Result struct {
	Entries  []Entry   `json:"entries"`
	Selected *Entry    `json:"selected,omitempty"`
	Draft    *DraftRef `json:"draft,omitempty"`
	Offset   int       `json:"offset"`
	Total    int       `json:"total"`
}

func Serve(input io.Reader, output io.Writer, dataDir string) error {
	pipe := appplugin.NewPipe(input, output)
	msg, err := pipe.Read()
	if err != nil {
		return err
	}
	manifest := Manifest()
	if !manifest.Accepts(msg, "hello") {
		return errors.New("invalid host handshake")
	}
	if err := pipe.Write(manifest.Handshake("ready"), nil); err != nil {
		return err
	}
	msg, err = pipe.Read()
	if err != nil {
		return err
	}
	if msg.Type != "request" {
		return errors.New("expected plugin request")
	}
	var req Request
	if err := json.Unmarshal(msg.Payload, &req); err != nil {
		return pipe.Reply(msg, nil, err)
	}
	result, err := invoke(filepath.Join(dataDir, "ideas.json"), pipe, msg.Method, req)
	return pipe.Reply(msg, result, err)
}

func invoke(path string, pipe *appplugin.Pipe, method string, req Request) (Result, error) {
	entries, err := readEntries(path)
	if err != nil {
		return Result{}, err
	}
	index := slices.IndexFunc(entries, func(e Entry) bool { return e.ID == req.IdeaID })
	switch {
	case method == "view.open" || method == "view.action" && req.Action == "open-idea":
		return page(entries, req.Offset, index), nil
	case method == "view.action" && req.Action == "add-idea":
		text := strings.TrimSpace(req.Text)
		if text == "" || len(text) > MaxTextSize {
			return Result{}, errors.New("invalid-note")
		}
		if index < 0 {
			if req.IdeaID != "" {
				return Result{}, errors.New("idea-changed")
			}
			entries = append([]Entry{{ID: rand.Text()}}, entries...)
			index = 0
		} else if entries[index].Status == "" {
			return Result{}, errors.New("idea-changed")
		}
		entries[index].Title = noteTitle(text)
		entries[index].Text, entries[index].Status, entries[index].OwnText = text, "", true
		return page(entries, req.Offset, index), writeEntries(path, entries)
	case method == "view.action" && req.Action == "delete-idea":
		if req.IdeaID == "" {
			return Result{}, errors.New("idea-changed")
		}
		if index >= 0 {
			entries = slices.Delete(entries, index, index+1)
			if err := writeEntries(path, entries); err != nil {
				return Result{}, err
			}
		}
		return page(entries, req.Offset, -1), nil
	case method == "task.run" && req.Action == "capture-link":
		return capture(path, pipe, entries, req)
	case method == "view.action" && req.Action == "write-draft":
		if index < 0 || entries[index].Status != "" || req.Draft.IdeaID != req.IdeaID {
			return Result{}, errors.New("idea-changed")
		}
		var draft DraftRef
		if err := callHost(pipe, "drafts.create", req.Draft, &draft); err != nil {
			return Result{}, err
		}
		result := page(entries, req.Offset, index)
		result.Draft = &draft
		return result, nil
	}
	return Result{}, errors.New("unsupported-action")
}

func page(entries []Entry, offset, index int) Result {
	offset = min(max(offset, 0), max(0, (len(entries)-1)/PageSize*PageSize))
	result := Result{Offset: offset, Total: len(entries)}
	for _, entry := range entries[offset:min(offset+PageSize, len(entries))] {
		entry.Text, entry.InputURL, entry.SourceURL = "", "", ""
		result.Entries = append(result.Entries, entry)
	}
	if index >= 0 {
		result.Selected = &entries[index]
	}
	return result
}

func capture(path string, pipe *appplugin.Pipe, entries []Entry, req Request) (Result, error) {
	address, err := appplugin.ArticleURL(req.URL)
	if err != nil {
		return Result{}, err
	}
	index := slices.IndexFunc(entries, func(e Entry) bool { return e.InputURL == address || e.SourceURL == address })
	if index >= 0 && entries[index].Status == "" {
		return page(entries, index/PageSize*PageSize, index), nil
	}
	if index < 0 {
		u, _ := url.Parse(address)
		entries = append([]Entry{{ID: rand.Text(), InputURL: address, SourceURL: address, Title: u.Hostname()}}, entries...)
		index = 0
	}
	// Persist the source before fetching so an interrupted worker leaves a retryable entry.
	entries[index].Status = "fetch-failed"
	if err := writeEntries(path, entries); err != nil {
		return Result{}, err
	}
	var article appplugin.Article
	if err := callHost(pipe, "web.fetchArticle", address, &article); err != nil {
		return page(entries, index/PageSize*PageSize, index), nil
	}
	for i, entry := range entries {
		if i != index && entry.SourceURL == article.SourceURL && entry.Status == "" {
			entries = slices.Delete(entries, index, index+1)
			if i > index {
				i--
			}
			return page(entries, i/PageSize*PageSize, i), writeEntries(path, entries)
		}
	}
	entry := &entries[index]
	entry.SourceURL, entry.Title, entry.Text, entry.Author, entry.Status = article.SourceURL, article.Title, article.Excerpt, article.Author, ""
	return page(entries, index/PageSize*PageSize, index), writeEntries(path, entries)
}

func callHost(pipe *appplugin.Pipe, method string, input, output any) error {
	const requestID = "svc-1"
	if err := pipe.Write(appplugin.Message{Type: "request", RequestID: requestID, Method: method}, input); err != nil {
		return err
	}
	msg, err := pipe.Read()
	if err != nil {
		return err
	}
	if msg.Type != "result" || msg.RequestID != requestID || msg.Status != "ok" {
		return errors.New("host-action-failed")
	}
	return json.Unmarshal(msg.Payload, output)
}

func noteTitle(text string) string {
	title, _, _ := strings.Cut(text, "\n")
	runes := []rune(strings.TrimSpace(title))
	return string(runes[:min(len(runes), 100)])
}

func readEntries(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var entries []Entry
	err = json.NewDecoder(f).Decode(&entries)
	return entries, err
}

func writeEntries(path string, entries []Entry) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "ideas-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(entries)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
