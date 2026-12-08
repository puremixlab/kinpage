package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

const publishLibraryVersion = 5
const imagePublishLibraryVersion = 6
const MaxMobileImageBytes = 512 << 10

var (
	ErrPublishConflict        = errors.New("文章内容或发布操作与已保存的记录冲突")
	ErrPublishSiteUnavailable = errors.New("所选站点当前无法发布")
	ErrPublishDesktopMismatch = errors.New("所选桌面与工作区身份不匹配")
	ErrInvalidPublication     = errors.New("请检查要发布的文章和目标站点")
	ErrPublishJobChanged      = errors.New("发布任务已更改")
	uuidPattern               = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type PublishStatus string

const (
	PublishAccepted   PublishStatus = "accepted"
	PublishPublishing PublishStatus = "publishing"
	PublishVerifying  PublishStatus = "verifying"
	PublishCompleted  PublishStatus = "completed"
	PublishFailed     PublishStatus = "failed"
	PublishDesktop                  = "desktop"
	PublishMobile                   = "mobile"
)

func (s PublishStatus) Done() bool { return s == PublishCompleted || s == PublishFailed }

type PublishTask struct {
	TaskID    string          `json:"taskId"`
	DesktopID string          `json:"desktopId"`
	SiteID    string          `json:"siteId"`
	SiteName  string          `json:"siteName"`
	ArticleID string          `json:"articleId,omitempty"`
	Title     string          `json:"title"`
	Source    string          `json:"source"`
	Status    PublishStatus   `json:"status"`
	Version   uint64          `json:"version"`
	UpdatedAt int64           `json:"updatedAt"`
	Result    *PublishOutput  `json:"result,omitempty"`
	Failure   *PublishFailure `json:"failure,omitempty"`
}

type PublishOutput struct {
	CID        string             `json:"cid,omitempty"`
	ArticleURL string             `json:"articleUrl,omitempty"`
	Hosted     *HostedPublication `json:"hosted,omitempty"`
}

type HostedPublication struct {
	CID        string `json:"cid"`
	VerifiedAt int64  `json:"verifiedAt"`
}

type PublishFailure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PublishJob contains the local execution checkpoints for a public task.
type PublishJob struct {
	Task          PublishTask     `json:"task"`
	OperationID   string          `json:"operationId,omitempty"`
	RequestDigest string          `json:"requestDigest,omitempty"`
	MobileImage   string          `json:"mobileImage,omitempty"`
	Stage         int32           `json:"stage,omitempty"`
	NativeResult  json.RawMessage `json:"nativeResult,omitempty"`
	ArticlePath   string          `json:"articlePath,omitempty"`
	VerifyUntil   int64           `json:"verifyUntil,omitempty"`
}

type PublishSite struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CanPublish bool   `json:"canPublish"`
}

type MobilePublishRequest struct {
	SiteID    string `json:"siteId"`
	ArticleID string `json:"articleId"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Image     []byte `json:"-"`
}

type MobileImagePreparation func(article Article, name string, image []byte) (rollback func(), err error)

func (s *Store) PublishWorkspace() (string, []PublishSite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.DesktopID == "" {
		next := s.data
		if err := ensurePublishIdentity(&next); err != nil {
			return "", nil, err
		}
		if err := s.write(next); err != nil {
			return "", nil, err
		}
	}
	sites := make([]PublishSite, 0, len(s.data.Sites))
	for _, site := range s.data.Sites {
		if !site.Removed {
			sites = append(sites, PublishSite{ID: site.ID, Name: site.Name, CanPublish: s.canPublishFromMobile(site)})
		}
	}
	return s.data.DesktopID, sites, nil
}

func (s *Store) MatchesPublishDesktop(desktopID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.DesktopID != "" && strings.EqualFold(desktopID, s.data.DesktopID)
}

func ensurePublishIdentity(next *data) error {
	if next.DesktopID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		next.DesktopID = id
	}
	next.Version = max(next.Version, publishLibraryVersion)
	return nil
}

func (s *Store) canPublishFromMobile(site Site) bool {
	return !s.data.IPFSDisabled && !site.Removed && !site.Archived && site.ShouldPublishIPNS()
}

func newPublishTask(desktopID string, site Site, articleID, title, source string) (PublishTask, error) {
	id, err := newID()
	if err != nil {
		return PublishTask{}, err
	}
	return PublishTask{
		TaskID: strings.ToLower(id), DesktopID: desktopID, SiteID: site.ID, SiteName: site.Name,
		ArticleID: articleID, Title: title, Source: source, Status: PublishAccepted,
		Version: 1, UpdatedAt: time.Now().UnixMilli(),
	}, nil
}

func appendPublishJob(next *data, job PublishJob) {
	next.PublishJobs = append(slices.Clone(next.PublishJobs), job)
}

func (s *Store) AcceptDesktopPublication(siteID, articleID string) (PublishTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.publicationSiteLocked(siteID)
	if !ok {
		return PublishTask{}, ErrPublishSiteUnavailable
	}
	title := site.Name
	if articleID != "" {
		i := slices.IndexFunc(s.data.Articles, func(a Article) bool { return a.SiteID == site.ID && a.ID == articleID && !a.Removed })
		if i == -1 {
			return PublishTask{}, ErrInvalidPublication
		}
		title = s.data.Articles[i].Title
	}
	next := s.data
	if err := ensurePublishIdentity(&next); err != nil {
		return PublishTask{}, err
	}
	task, err := newPublishTask(next.DesktopID, site, articleID, title, PublishDesktop)
	if err != nil {
		return PublishTask{}, err
	}
	appendPublishJob(&next, PublishJob{Task: task})
	if err := s.write(next); err != nil {
		return PublishTask{}, err
	}
	return task, nil
}

func (s *Store) publicationSiteLocked(siteID string) (Site, bool) {
	for _, site := range s.data.Sites {
		if !site.Removed && strings.EqualFold(site.ID, siteID) {
			return site, true
		}
	}
	return Site{}, false
}

func (r MobilePublishRequest) digest(image string) string {
	r.SiteID, r.ArticleID = strings.ToUpper(r.SiteID), strings.ToUpper(r.ArticleID)
	r.Title = strings.TrimSpace(r.Title)
	body, _ := json.Marshal(r)
	if image != "" {
		body = append(append(body, 0), image...)
	}
	digest := sha256.Sum256(body)
	return hex.EncodeToString(digest[:])
}

func MobileImageName(image []byte) string {
	digest := sha256.Sum256(image)
	return "image-" + hex.EncodeToString(digest[:]) + ".jpg"
}

func mobileImageMarkdown(name string) string { return "\n\n![](" + name + ")\n" }

func (j PublishJob) MatchesArticle(article Article) bool {
	content := article.Content
	if j.MobileImage != "" {
		if len(article.Attachments) != 1 || article.Attachments[0] != j.MobileImage {
			return false
		}
		var ok bool
		if content, ok = strings.CutSuffix(content, mobileImageMarkdown(j.MobileImage)); !ok {
			return false
		}
	}
	return j.RequestDigest == (MobilePublishRequest{
		SiteID: article.SiteID, ArticleID: article.ID, Title: article.Title, Content: content,
	}).digest(j.MobileImage)
}

// AcceptMobilePublication commits the receipt together with the article. A
// replay reads the receipt before inspecting the target's current state.
func (s *Store) AcceptMobilePublication(desktopID, operationID string, request MobilePublishRequest) (PublishTask, bool, error) {
	return s.AcceptMobilePublicationWithImage(desktopID, operationID, request, nil)
}

func (s *Store) AcceptMobilePublicationWithImage(desktopID, operationID string, request MobilePublishRequest, prepare MobileImagePreparation) (PublishTask, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.DesktopID == "" || !strings.EqualFold(desktopID, s.data.DesktopID) {
		return PublishTask{}, false, ErrPublishDesktopMismatch
	}
	if !uuidPattern.MatchString(operationID) || !uuidPattern.MatchString(request.ArticleID) || !uuidPattern.MatchString(request.SiteID) {
		return PublishTask{}, false, ErrInvalidPublication
	}
	operationID = strings.ToUpper(operationID)
	request.ArticleID = strings.ToUpper(request.ArticleID)
	request.Title = strings.TrimSpace(request.Title)
	var image string
	if len(request.Image) != 0 {
		if len(request.Image) > MaxMobileImageBytes || prepare == nil {
			return PublishTask{}, false, ErrInvalidPublication
		}
		image = MobileImageName(request.Image)
	}
	digest := request.digest(image)
	for _, job := range s.data.PublishJobs {
		if job.OperationID == operationID {
			if job.RequestDigest != digest {
				return PublishTask{}, false, ErrPublishConflict
			}
			return clonePublishJob(job).Task, false, nil
		}
	}
	if request.Title == "" || strings.TrimSpace(request.Content) == "" {
		return PublishTask{}, false, ErrInvalidPublication
	}
	site, ok := s.publicationSiteLocked(request.SiteID)
	if !ok || !s.canPublishFromMobile(site) {
		return PublishTask{}, false, ErrPublishSiteUnavailable
	}
	task, err := newPublishTask(s.data.DesktopID, site, request.ArticleID, request.Title, PublishMobile)
	if err != nil {
		return PublishTask{}, false, err
	}
	job := PublishJob{Task: task, OperationID: operationID, RequestDigest: digest, MobileImage: image}
	for _, article := range s.data.Articles {
		if !strings.EqualFold(article.ID, request.ArticleID) {
			continue
		}
		if image != "" || !job.MatchesArticle(article) || slices.ContainsFunc(s.data.PublishJobs, func(previous PublishJob) bool {
			return previous.OperationID != "" && strings.EqualFold(previous.Task.ArticleID, article.ID)
		}) {
			return PublishTask{}, false, ErrPublishConflict
		}
		// An older desktop may have saved this article before the shared queue existed.
		job.Task.ArticleID = article.ID
		next := s.data
		appendPublishJob(&next, job)
		if err = s.write(next); err != nil {
			return PublishTask{}, false, err
		}
		return job.Task, true, nil
	}
	var stage DraftPreparation
	content := request.Content
	if image != "" {
		content += mobileImageMarkdown(image)
		stage = func(article Article, _ []string) (Article, func(), error) {
			rollback, err := prepare(article, image, request.Image)
			if err == nil {
				article.Attachments = []string{image}
			}
			return article, rollback, err
		}
	}
	if _, err := s.saveArticleLocked(site.ID, "", request.Title, content, "", stage, nil, &job); err != nil {
		return PublishTask{}, false, err
	}
	return job.Task, true, nil
}

func clonePublishJob(job PublishJob) PublishJob {
	job.NativeResult = slices.Clone(job.NativeResult)
	if job.Task.Result != nil {
		result := *job.Task.Result
		if result.Hosted != nil {
			hosted := *result.Hosted
			result.Hosted = &hosted
		}
		job.Task.Result = &result
	}
	if job.Task.Failure != nil {
		failure := *job.Task.Failure
		job.Task.Failure = &failure
	}
	return job
}

func (s *Store) PublishJobs() []PublishJob {
	s.mu.Lock()
	defer s.mu.Unlock()
	jobs := make([]PublishJob, 0, len(s.data.PublishJobs))
	for _, job := range s.data.PublishJobs {
		jobs = append(jobs, clonePublishJob(job))
	}
	return jobs
}

func (s *Store) PublishJob(taskID string) (PublishJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.publishJob(taskID)
}

// ObservePublishJob returns the state and the notification for a later update
// under one lock so a waiting caller does not miss a fast completion.
func (s *Store) ObservePublishJob(taskID string) (PublishJob, bool, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.publishJobChanges == nil {
		s.publishJobChanges = make(chan struct{})
	}
	job, ok := s.publishJob(taskID)
	return job, ok, s.publishJobChanges
}

func (s *Store) signalPublishJobChanges() {
	if s.publishJobChanges != nil {
		close(s.publishJobChanges)
		s.publishJobChanges = nil
	}
}

func (s *Store) publishJob(taskID string) (PublishJob, bool) {
	for _, job := range s.data.PublishJobs {
		if strings.EqualFold(job.Task.TaskID, taskID) {
			return clonePublishJob(job), true
		}
	}
	return PublishJob{}, false
}

func (s *Store) NextPublishJob() (PublishJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, job := range s.data.PublishJobs {
		if !job.Task.Status.Done() {
			return clonePublishJob(job), true
		}
	}
	return PublishJob{}, false
}

func (s *Store) UpdatePublishJob(job *PublishJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, current := range s.data.PublishJobs {
		if current.Task.TaskID != job.Task.TaskID {
			continue
		}
		if current.Task.Status.Done() || current.Task.Version != job.Task.Version {
			return ErrPublishJobChanged
		}
		updated := clonePublishJob(*job)
		updated.Task.Version++
		updated.Task.UpdatedAt = time.Now().UnixMilli()
		next := s.data
		next.PublishJobs = slices.Clone(next.PublishJobs)
		next.PublishJobs[i] = updated
		if err := s.write(next); err != nil {
			return err
		}
		*job = clonePublishJob(updated)
		return nil
	}
	return ErrPublishJobChanged
}
