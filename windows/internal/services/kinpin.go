package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	cidlib "github.com/ipfs/go-cid"
)

const DefaultKinpinBaseURL = "http://localhost:8790"

var kinpinSlugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,38}[a-z0-9])?$`)
var kinpinPeerIDPattern = regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{16,128}$`)

// ValidKinpinSlug reports whether slug satisfies Kinpage Hosting's rules:
// 1-40 lowercase ASCII letters, digits, or hyphens; starts and ends with a
// letter or digit; no consecutive hyphens.
func ValidKinpinSlug(slug string) bool {
	return kinpinSlugPattern.MatchString(slug) && !strings.Contains(slug, "--")
}

// ValidKinpinSource performs basic syntactic validation for an ENS name, native
// IPNS key name, /ipns/<name>, or ipns://<name>.
func ValidKinpinSource(source string) bool {
	s := strings.TrimSpace(source)
	if s == "" || len(s) > 255 || strings.ContainsAny(s, " \t\r\n?#\\") {
		return false
	}
	return true
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

// KinpinServerOrigin normalizes and validates the Kinpage Hosting API base URL.
// Plain HTTP is permitted only for loopback hosts (e.g. http://localhost:8790);
// remote deployments must use HTTPS.
func KinpinServerOrigin(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = DefaultKinpinBaseURL
	}
	if !strings.Contains(value, "://") {
		hostPart := value
		if idx := strings.IndexByte(hostPart, '/'); idx >= 0 {
			hostPart = hostPart[:idx]
		}
		h := hostPart
		if parsedHost, _, err := net.SplitHostPort(hostPart); err == nil {
			h = parsedHost
		}
		if isLoopbackHost(strings.Trim(h, "[]")) {
			value = "http://" + value
		} else {
			value = "https://" + value
		}
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || (u.Path != "" && u.Path != "/") || strings.ContainsAny(value, "\r\n\\") || strings.HasSuffix(u.Host, ":") {
		return "", errors.New("Kinpin 服务地址必须是有效的 HTTP(仅本机) 或 HTTPS 地址，不含路径和凭据")
	}
	host := u.Hostname()
	if host == "" || strings.Contains(host, "%") || (net.ParseIP(host) == nil && (len(host) > 253 || !plausibleServerHost.MatchString(host))) {
		return "", errors.New("Kinpin 服务地址无效")
	}
	if u.Scheme == "http" && !isLoopbackHost(host) {
		return "", errors.New("远程 Kinpin 服务地址必须使用 HTTPS")
	}
	if port := u.Port(); port != "" {
		n, e := strconv.Atoi(port)
		if e != nil || n < 1 || n > 65535 {
			return "", errors.New("Kinpin 服务端口无效")
		}
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

// KinpinSnapshot describes a single verified snapshot returned by Kinpage Hosting.
type KinpinSnapshot struct {
	ID         string `json:"id"`
	CID        string `json:"cid"`
	Path       string `json:"path"`
	VerifiedAt string `json:"verifiedAt"`
	URL        string `json:"url"`
}

// KinpinSite describes a registered site and its sync/snapshot state.
type KinpinSite struct {
	Slug        string           `json:"slug"`
	Source      string           `json:"source"`
	Status      string           `json:"status"`
	SwarmPeerID string           `json:"swarmPeerId,omitempty"`
	URL         string           `json:"url"`
	LastChecked string           `json:"lastChecked,omitempty"`
	Observed    string           `json:"observed,omitempty"`
	LastError   string           `json:"lastError,omitempty"`
	Current     *KinpinSnapshot  `json:"current,omitempty"`
	Snapshots   []KinpinSnapshot `json:"snapshots"`
}

// KinpinConfigInfo is the non-secret summary of a site's saved Kinpin config.
type KinpinConfigInfo struct {
	Configured bool   `json:"configured"`
	Server     string `json:"server,omitempty"`
	Slug       string `json:"slug,omitempty"`
	Source     string `json:"source,omitempty"`
	LastURL    string `json:"lastUrl,omitempty"`
	LastCID    string `json:"lastCid,omitempty"`
}

// KinpinAPIError captures a structured HTTP error returned by Kinpage Hosting.
type KinpinAPIError struct {
	StatusCode int
	Message    string
}

func (e *KinpinAPIError) Error() string {
	var hint string
	switch e.StatusCode {
	case http.StatusBadRequest:
		hint = "请求参数或站点标识无效"
	case http.StatusUnauthorized:
		hint = "管理令牌缺失或无效，请核对 API 地址和令牌"
	case http.StatusNotFound:
		hint = "站点尚未在 Kinpin 登记"
	case http.StatusConflict:
		hint = "该 slug 已绑定其他来源，请更换 slug 或使用原来源"
	case http.StatusInternalServerError:
		hint = "服务端保存失败，请稍后重试"
	default:
		hint = fmt.Sprintf("Kinpin 返回 HTTP %d", e.StatusCode)
	}
	if strings.TrimSpace(e.Message) != "" {
		return hint + "（" + strings.TrimSpace(e.Message) + "）"
	}
	return hint
}

func canonicalCIDString(raw string) (string, bool) {
	c, err := cidlib.Decode(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}
	return cidlib.NewCidV1(c.Type(), c.Hash()).String(), true
}

// KinpinPathMatchesCID checks whether a Kinpin snapshot path (e.g. "/ipfs/<CID>")
// refers to the root of expectedCID, normalizing CIDv0 and CIDv1 encodings.
func KinpinPathMatchesCID(snapshotPath, expectedCID string) bool {
	want, ok := canonicalCIDString(expectedCID)
	if !ok {
		return false
	}
	p := strings.TrimSpace(snapshotPath)
	if !strings.HasPrefix(p, "/ipfs/") {
		return false
	}
	rest := strings.TrimRight(strings.TrimPrefix(p, "/ipfs/"), "/")
	if rest == "" || strings.Contains(rest, "/") {
		return false
	}
	got, ok := canonicalCIDString(rest)
	return ok && got == want
}

// KinpinSiteMatchesCID reports whether site.Current is present and matches expectedCID.
func KinpinSiteMatchesCID(site KinpinSite, expectedCID string) bool {
	if site.Current == nil {
		return false
	}
	return KinpinPathMatchesCID(site.Current.Path, expectedCID)
}

func parseKinpinAPIError(statusCode int, body []byte) error {
	var errBody struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &errBody)
	return &KinpinAPIError{StatusCode: statusCode, Message: errBody.Error}
}

func (c *Client) kinpinDo(method, endpoint, token string, body any, out any, expectedStatuses ...int) (int, error) {
	return c.kinpinDoContext(context.Background(), method, endpoint, token, body, out, expectedStatuses...)
}

func (c *Client) kinpinDoContext(ctx context.Context, method, endpoint, token string, body any, out any, expectedStatuses ...int) (int, error) {
	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return 0, errors.New("请求无效")
		}
		if len(payload) > 4096 {
			return 0, errors.New("登记请求超出 4 KiB 限制")
		}
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return 0, errors.New("Kinpin 服务地址无效")
	}
	if token != "" {
		if !validToken(token) {
			return 0, errors.New("Kinpin 管理令牌无效")
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, errors.New("无法连接 Kinpin 服务")
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, (512<<10)+1))
	if err != nil || len(b) > 512<<10 {
		return resp.StatusCode, errors.New("Kinpin 服务响应无效")
	}
	okStatus := false
	for _, s := range expectedStatuses {
		if resp.StatusCode == s {
			okStatus = true
			break
		}
	}
	if !okStatus {
		return resp.StatusCode, parseKinpinAPIError(resp.StatusCode, b)
	}
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			return resp.StatusCode, errors.New("Kinpin 服务响应格式无效")
		}
	}
	return resp.StatusCode, nil
}

// KinpinHealth calls GET /healthz without authentication to verify reachability.
func (c *Client) KinpinHealth(server string) error {
	origin, err := KinpinServerOrigin(server)
	if err != nil {
		return err
	}
	var out struct {
		Status string `json:"status"`
	}
	if _, err := c.kinpinDo(http.MethodGet, origin+"/healthz", "", nil, &out, http.StatusOK); err != nil {
		return err
	}
	if out.Status != "ok" {
		return errors.New("Kinpin 健康检查返回异常状态")
	}
	return nil
}

// KinpinListSites calls GET /api/v1/sites.
func (c *Client) KinpinListSites(server, token string) ([]KinpinSite, error) {
	origin, err := KinpinServerOrigin(server)
	if err != nil {
		return nil, err
	}
	if !validToken(token) {
		return nil, errors.New("Kinpin 管理令牌无效")
	}
	var sites []KinpinSite
	if _, err := c.kinpinDo(http.MethodGet, origin+"/api/v1/sites", token, nil, &sites, http.StatusOK); err != nil {
		return nil, err
	}
	return sites, nil
}

// KinpinVerify checks both GET /healthz connectivity and Bearer token authorization.
func (c *Client) KinpinVerify(server, token string) error {
	if err := c.KinpinHealth(server); err != nil {
		return err
	}
	_, err := c.KinpinListSites(server, token)
	return err
}

// ValidKinpinPeerID reports whether peerID is a plausible base58 IPFS peer ID.
func ValidKinpinPeerID(peerID string) bool {
	return kinpinPeerIDPattern.MatchString(peerID)
}

// KinpinSwarmAddress builds the secure WebSocket swarm multiaddr for a
// configured HTTPS Kinpin server and a validated peer ID.
func KinpinSwarmAddress(server, peerID string) (string, bool) {
	if !ValidKinpinPeerID(peerID) {
		return "", false
	}
	origin, err := KinpinServerOrigin(server)
	if err != nil {
		return "", false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" {
		return "", false
	}
	host, port := u.Hostname(), u.Port()
	if port == "" {
		port = "443"
	}
	// The Kubo RPC resolves DNS before dialing. Carry the hostname through TLS and HTTP.
	protocol, tls := "dns", "/tls/sni/"+host
	if ip := net.ParseIP(host); ip != nil {
		tls = "/tls"
		if ipv4 := ip.To4(); ipv4 != nil {
			protocol, host = "ip4", ipv4.String()
		} else {
			protocol, host = "ip6", ip.String()
		}
	}
	return "/" + protocol + "/" + host + "/tcp/" + port + tls + "/ws/p2p/" + peerID, true
}

func (c *Client) kinpinRegisterSite(server, token, slug, source string) (KinpinSite, int, error) {
	origin, err := KinpinServerOrigin(server)
	if err != nil {
		return KinpinSite{}, 0, err
	}
	if !validToken(token) {
		return KinpinSite{}, 0, errors.New("Kinpin 管理令牌无效")
	}
	if !ValidKinpinSlug(slug) {
		return KinpinSite{}, 0, errors.New("Kinpin 站点标识（slug）无效")
	}
	source = strings.TrimSpace(source)
	if !ValidKinpinSource(source) {
		return KinpinSite{}, 0, errors.New("Kinpin 来源名称无效")
	}
	var site KinpinSite
	status, err := c.kinpinDo(http.MethodPost, origin+"/api/v1/sites", token, map[string]string{
		"slug":   slug,
		"source": source,
	}, &site, http.StatusCreated, http.StatusOK)
	return site, status, err
}

// KinpinRegisterSite calls POST /api/v1/sites to register a site.
func (c *Client) KinpinRegisterSite(server, token, slug, source string) (KinpinSite, error) {
	site, _, err := c.kinpinRegisterSite(server, token, slug, source)
	return site, err
}

// KinpinSiteStatus calls GET /api/v1/sites/{slug}.
func (c *Client) KinpinSiteStatus(server, token, slug string) (KinpinSite, error) {
	return c.KinpinSiteStatusContext(context.Background(), server, token, slug)
}

func (c *Client) KinpinSiteStatusContext(ctx context.Context, server, token, slug string) (KinpinSite, error) {
	origin, err := KinpinServerOrigin(server)
	if err != nil {
		return KinpinSite{}, err
	}
	if !validToken(token) {
		return KinpinSite{}, errors.New("Kinpin 管理令牌无效")
	}
	if !ValidKinpinSlug(slug) {
		return KinpinSite{}, errors.New("Kinpin 站点标识（slug）无效")
	}
	var site KinpinSite
	_, err = c.kinpinDoContext(ctx, http.MethodGet, origin+"/api/v1/sites/"+url.PathEscape(slug), token, nil, &site, http.StatusOK)
	return site, err
}

// KinpinSyncSite calls POST /api/v1/sites/{slug}/sync with an empty request body.
func (c *Client) KinpinSyncSite(server, token, slug string) (KinpinSite, error) {
	origin, err := KinpinServerOrigin(server)
	if err != nil {
		return KinpinSite{}, err
	}
	if !validToken(token) {
		return KinpinSite{}, errors.New("Kinpin 管理令牌无效")
	}
	if !ValidKinpinSlug(slug) {
		return KinpinSite{}, errors.New("Kinpin 站点标识（slug）无效")
	}
	var site KinpinSite
	_, err = c.kinpinDo(http.MethodPost, origin+"/api/v1/sites/"+url.PathEscape(slug)+"/sync", token, nil, &site, http.StatusAccepted)
	return site, err
}

// KinpinSyncer abstracts the Kinpin client calls needed during publish/sync.
type KinpinSyncer interface {
	KinpinRegisterSite(server, token, slug, source string) (KinpinSite, error)
	KinpinSyncSite(server, token, slug string) (KinpinSite, error)
}

// SyncKinpinPublished registers (if not yet registered) and queues a sync on
// Kinpage Hosting for the published site. Returns zero value and nil error when
// Kinpin is not configured for siteID.
func SyncKinpinPublished(root, siteID, ipns, ens, cid string, syncer KinpinSyncer) (KinpinSite, error) {
	cfg, err := LoadConfig(root, siteID, "kinpin")
	if err != nil {
		return KinpinSite{}, err
	}
	if cfg.Token == "" {
		return KinpinSite{}, nil
	}
	source := strings.TrimSpace(cfg.KinpinSource)
	if source == "" {
		source = strings.TrimSpace(ipns)
	}
	if source == "" && strings.HasSuffix(strings.ToLower(strings.TrimSpace(ens)), ".eth") {
		source = strings.TrimSpace(ens)
	}
	if source == "" {
		return KinpinSite{}, errors.New("缺少站点 IPNS 或 ENS 来源，请先发布站点")
	}

	site, err := syncer.KinpinSyncSite(cfg.Server, cfg.Token, cfg.Name)
	if err != nil {
		var apiErr *KinpinAPIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			if c, ok := syncer.(*Client); ok {
				var status int
				site, status, err = c.kinpinRegisterSite(cfg.Server, cfg.Token, cfg.Name, source)
				if err != nil {
					return KinpinSite{}, err
				}
				if status == http.StatusOK {
					if synced, syncErr := c.KinpinSyncSite(cfg.Server, cfg.Token, cfg.Name); syncErr == nil {
						site = synced
					}
				}
			} else {
				site, err = syncer.KinpinRegisterSite(cfg.Server, cfg.Token, cfg.Name, source)
				if err != nil {
					return KinpinSite{}, err
				}
			}
		} else {
			return KinpinSite{}, err
		}
	}

	updated := cfg
	if site.URL != "" {
		updated.LastURL = site.URL
	}
	if cid != "" {
		updated.LastCID = cid
	}
	if updated.KinpinSource == "" && site.Source != "" {
		updated.KinpinSource = site.Source
	}
	if ValidKinpinPeerID(site.SwarmPeerID) {
		updated.KinpinSwarmPeerID = site.SwarmPeerID
	}
	if updated != cfg {
		_ = SaveConfig(root, siteID, "kinpin", updated)
	}
	return site, nil
}
