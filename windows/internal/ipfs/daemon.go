package ipfs

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"windows/internal/sitecleanup"
)

type daemonSnapshot struct {
	running bool
	online  bool
	api     string
	gateway string
	exited  <-chan struct{}
	version string
}

func (c *Client) clearDaemonState() {
	c.stateMu.Lock()
	c.process = nil
	c.exited = nil
	c.ownedAPI = ""
	c.ownedGateway = ""
	c.offline = false
	c.version = ""
	c.stateMu.Unlock()
}

func (c *Client) setDaemonState(process *exec.Cmd, exited <-chan struct{}, offline bool, api, gateway string) {
	c.stateMu.Lock()
	c.process = process
	c.exited = exited
	c.offline = offline
	c.ownedAPI = api
	c.ownedGateway = gateway
	c.version = ""
	c.stateMu.Unlock()
}

func (c *Client) snapshot() daemonSnapshot {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	if c.process == nil || c.ownedAPI == "" {
		return daemonSnapshot{}
	}
	select {
	case <-c.exited:
		return daemonSnapshot{}
	default:
		return daemonSnapshot{
			running: true,
			online:  !c.offline,
			api:     c.ownedAPI,
			gateway: c.ownedGateway,
			exited:  c.exited,
			version: c.version,
		}
	}
}

func (c *Client) Alive() bool {
	return c.snapshot().running
}

func (c *Client) ensureCommandDaemon() (bool, error) {
	if c.process != nil {
		select {
		case <-c.exited:
			c.clearDaemonState()
		default:
			if c.ownedAPI == "" {
				return false, errors.New("Kubo API 身份未经核验")
			}
			return false, nil
		}
	}
	if present, err := sitecleanup.KuboRepoPresent(c.repo); err != nil || !present {
		if err != nil {
			return false, err
		}
		return false, errors.New("Kubo 仓库不存在")
	}
	if err := c.validateKeyAPI(); err != nil {
		return false, err
	}
	if err := sitecleanup.CheckOfflineKuboRepo(c.repo); err != nil {
		return false, err
	}
	if err := c.startLocked(true); err != nil {
		return false, err
	}
	return true, nil
}

func (c *Client) Init() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.process != nil {
		select {
		case <-c.exited:
			c.clearDaemonState()
		default:
			return errors.New("Kubo 正在运行，不能修改仓库配置")
		}
	}
	repoInfo, repoErr := os.Lstat(c.repo)
	if repoErr == nil {
		if !repoInfo.IsDir() || repoInfo.Mode()&os.ModeSymlink != 0 {
			return errors.New("Kubo 仓库目录无效")
		}
	} else if !errors.Is(repoErr, os.ErrNotExist) {
		return repoErr
	}
	if err := c.validateKeyAPI(); err != nil {
		return err
	}
	path := filepath.Join(c.repo, "config")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, c.executable, "--offline", "init", "--empty-repo")
		c.configure(cmd)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("Kubo 初始化失败：%s: %w", strings.TrimSpace(string(out)), err)
		}
	} else if err != nil {
		return err
	}
	if present, err := sitecleanup.KuboRepoPresent(c.repo); err != nil || !present {
		if err != nil {
			return err
		}
		return errors.New("Kubo 仓库不存在")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16<<20 {
		return errors.New("Kubo 配置无效")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	actual, err := f.Stat()
	if err != nil || !actual.Mode().IsRegular() || !os.SameFile(info, actual) {
		f.Close()
		return errors.New("Kubo 配置已改变")
	}
	b, err := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || len(b) > 16<<20 {
		return errors.New("Kubo 配置读取失败")
	}
	var config map[string]json.RawMessage
	if json.Unmarshal(b, &config) != nil || config == nil {
		return errors.New("Kubo 配置无效")
	}
	var addresses map[string]json.RawMessage
	if len(config["Addresses"]) > 0 && json.Unmarshal(config["Addresses"], &addresses) != nil {
		return errors.New("Kubo 地址配置无效")
	}
	if addresses == nil {
		addresses = map[string]json.RawMessage{}
	}
	addresses["API"] = json.RawMessage(`"/ip4/127.0.0.1/tcp/0"`)
	addresses["Gateway"] = json.RawMessage(`"/ip4/127.0.0.1/tcp/0"`)
	// Keep local RPC and gateway private while allowing peers to reach the node
	// over both IP families and QUIC, including during NAT hole punching.
	addresses["Swarm"] = json.RawMessage(`["/ip4/0.0.0.0/tcp/0","/ip6/::/tcp/0","/ip4/0.0.0.0/udp/0/quic-v1","/ip6/::/udp/0/quic-v1"]`)
	config["Addresses"], err = json.Marshal(addresses)
	if err != nil {
		return err
	}
	var dns map[string]json.RawMessage
	if len(config["DNS"]) > 0 && json.Unmarshal(config["DNS"], &dns) != nil {
		return errors.New("Kubo DNS 配置无效")
	}
	if dns == nil {
		dns = map[string]json.RawMessage{}
	}
	var resolvers map[string]json.RawMessage
	if len(dns["Resolvers"]) > 0 && json.Unmarshal(dns["Resolvers"], &resolvers) != nil {
		return errors.New("Kubo DNS 解析配置无效")
	}
	if resolvers == nil {
		resolvers = map[string]json.RawMessage{}
	}
	if _, exists := resolvers["eth."]; !exists {
		resolvers["eth."] = json.RawMessage(`"https://dns.eth.limo/dns-query"`)
	}
	if _, exists := resolvers["bit."]; !exists {
		resolvers["bit."] = json.RawMessage(`"https://dns.eth.limo/dns-query"`)
	}
	if _, exists := resolvers["sol."]; !exists {
		resolvers["sol."] = json.RawMessage(`"https://dns.eth.limo/dns-query"`)
	}
	if _, exists := resolvers["fc."]; !exists {
		resolvers["fc."] = json.RawMessage(`"https://dns.eth.limo/dns-query"`)
	}
	dns["Resolvers"], err = json.Marshal(resolvers)
	if err != nil {
		return err
	}
	config["DNS"], err = json.Marshal(dns)
	if err != nil {
		return err
	}
	if err = applyKuboDefaults(config, c.repo); err != nil {
		return err
	}
	if err = applyWebUICORS(config); err != nil {
		return err
	}
	b, err = json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(c.repo, ".config-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0600); err == nil {
		_, err = tmp.Write(b)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(name, path)
}

// applyKuboDefaults sets desktop defaults while preserving explicit overrides
// and unknown configuration fields.
func applyKuboDefaults(config map[string]json.RawMessage, repo string) error {
	unmarshalObject := func(raw json.RawMessage, label string) (map[string]json.RawMessage, error) {
		var obj map[string]json.RawMessage
		if len(raw) > 0 && string(bytes.TrimSpace(raw)) != "null" {
			if json.Unmarshal(raw, &obj) != nil {
				return nil, fmt.Errorf("Kubo %s配置无效", label)
			}
		}
		if obj == nil {
			obj = map[string]json.RawMessage{}
		}
		return obj, nil
	}

	autoNAT, err := unmarshalObject(config["AutoNAT"], "AutoNAT ")
	if err != nil {
		return err
	}
	if _, exists := autoNAT["ServiceMode"]; !exists {
		autoNAT["ServiceMode"] = json.RawMessage(`"disabled"`)
	}
	if config["AutoNAT"], err = json.Marshal(autoNAT); err != nil {
		return err
	}

	routing, err := unmarshalObject(config["Routing"], "Routing ")
	if err != nil {
		return err
	}
	routingType := ""
	if raw, exists := routing["Type"]; exists {
		_ = json.Unmarshal(raw, &routingType)
	}
	if routingType == "" || routingType == "auto" {
		routingType = "autoclient"
		routing["Type"] = json.RawMessage(`"autoclient"`)
	}
	if routingType == "autoclient" && hasOnlyAuto(routing["DelegatedRouters"]) && usesMainnetAutoConf(config, repo) {
		// Kubo's "auto" excludes delegated endpoints that also use Amino DHT.
		// Add its mainnet service as a second viewpoint for provider and IPNS reads.
		routing["DelegatedRouters"] = json.RawMessage(`[
			"auto",
			"https://delegated-ipfs.dev/routing/v1/providers",
			"https://delegated-ipfs.dev/routing/v1/ipns"
		]`)
	}
	if config["Routing"], err = json.Marshal(routing); err != nil {
		return err
	}

	swarm, err := unmarshalObject(config["Swarm"], "Swarm ")
	if err != nil {
		return err
	}
	connMgr, err := unmarshalObject(swarm["ConnMgr"], "Swarm.ConnMgr ")
	if err != nil {
		return err
	}
	if _, exists := connMgr["Type"]; !exists {
		connMgr["Type"] = json.RawMessage(`"basic"`)
	}
	if _, exists := connMgr["LowWater"]; !exists {
		connMgr["LowWater"] = json.RawMessage(`20`)
	}
	if _, exists := connMgr["HighWater"]; !exists {
		connMgr["HighWater"] = json.RawMessage(`40`)
	}
	if _, exists := connMgr["GracePeriod"]; !exists {
		connMgr["GracePeriod"] = json.RawMessage(`"1m0s"`)
	}
	if swarm["ConnMgr"], err = json.Marshal(connMgr); err != nil {
		return err
	}

	relayService, err := unmarshalObject(swarm["RelayService"], "Swarm.RelayService ")
	if err != nil {
		return err
	}
	if _, exists := relayService["Enabled"]; !exists {
		relayService["Enabled"] = json.RawMessage(`false`)
	}
	if swarm["RelayService"], err = json.Marshal(relayService); err != nil {
		return err
	}

	config["Swarm"], err = json.Marshal(swarm)
	return err
}

func hasOnlyAuto(raw json.RawMessage) bool {
	var values []string
	return json.Unmarshal(raw, &values) == nil && len(values) == 1 && values[0] == "auto"
}

func usesMainnetAutoConf(config map[string]json.RawMessage, repo string) bool {
	if !hasOnlyAuto(config["Bootstrap"]) || os.Getenv("LIBP2P_FORCE_PNET") == "1" {
		return false
	}
	var autoConf struct {
		Enabled *bool
		URL     string
	}
	if raw, exists := config["AutoConf"]; exists && json.Unmarshal(raw, &autoConf) != nil {
		return false
	}
	if autoConf.Enabled != nil && !*autoConf.Enabled {
		return false
	}
	if autoConf.URL != "" && autoConf.URL != "https://conf.ipfs-mainnet.org/autoconf.json" {
		return false
	}
	_, err := os.Lstat(filepath.Join(repo, "swarm.key"))
	return errors.Is(err, os.ErrNotExist)
}

// Start owns the daemon process it creates. Offline mode is intended for tests.
func (c *Client) Start(offline bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.startLocked(offline)
}

func (c *Client) startLocked(offline bool) error {
	if c.process != nil {
		select {
		case <-c.exited:
			c.clearDaemonState()
		default:
			return errors.New("Kubo is already running")
		}
	}
	if err := c.validateKeyAPI(); err != nil {
		return err
	}
	if present, err := sitecleanup.KuboRepoPresent(c.repo); err != nil || !present {
		if err != nil {
			return err
		}
		return errors.New("Kubo 仓库不存在")
	}
	if err := sitecleanup.CheckOfflineKuboRepo(c.repo); err != nil {
		return err
	}
	c.clearDaemonState()
	args := []string{"daemon"}
	if offline {
		args = append(args, "--offline")
	}
	cmd := exec.Command(c.executable, args...)
	c.configure(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	type daemonAddresses struct{ api, gateway string }
	ready := make(chan daemonAddresses, 1)
	if err := cmd.Start(); err != nil {
		return err
	}
	assignDaemonJob(cmd.Process.Pid)
	exited := make(chan struct{})
	go func() {
		scanner := bufio.NewScanner(stdout)
		announcedAPI := ""
		announcedGateway := ""
		for scanner.Scan() {
			line := scanner.Text()
			if index := strings.Index(line, "RPC API server listening on "); index >= 0 {
				announcedAPI = strings.TrimSpace(line[index+len("RPC API server listening on "):])
			}
			if index := strings.Index(line, "Gateway server listening on "); index >= 0 {
				announcedGateway = strings.TrimSpace(line[index+len("Gateway server listening on "):])
			}
			if strings.Contains(line, "Daemon is ready") {
				select {
				case ready <- daemonAddresses{api: announcedAPI, gateway: announcedGateway}:
				default:
				}
			}
		}
	}()
	var waitErr error
	go func() {
		waitErr = cmd.Wait()
		close(exited)
	}()
	select {
	case announced := <-ready:
		select {
		case <-exited:
			return fmt.Errorf("Kubo daemon exited before startup: %v", waitErr)
		default:
		}
		api := ""
		gateway := ""
		if b, err := os.ReadFile(filepath.Join(c.repo, "api")); err == nil && len(b) <= 512 && loopbackAPI.MatchString(announced.api) && strings.TrimSpace(string(b)) == announced.api {
			api = announced.api
		}
		if loopbackAPI.MatchString(announced.gateway) && !strings.HasSuffix(announced.gateway, "/tcp/0") {
			gateway = "http://127.0.0.1:" + strings.TrimPrefix(announced.gateway, "/ip4/127.0.0.1/tcp/")
		}
		if api == "" {
			_ = cmd.Process.Kill()
			<-exited
			c.clearDaemonState()
			return errors.New("Kubo API 地址未通过核验")
		}
		c.setDaemonState(cmd, exited, offline, api, gateway)
		return nil
	case <-exited:
		return fmt.Errorf("Kubo daemon exited before startup: %v", waitErr)
	case <-time.After(45 * time.Second):
		_ = cmd.Process.Kill()
		<-exited
		return errors.New("Kubo daemon startup timed out")
	}
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeLocked()
}

func (c *Client) closeLocked() error {
	if c.process == nil {
		return nil
	}
	proc, exited := c.process.Process, c.exited
	defer c.clearDaemonState()
	select {
	case <-exited:
		return nil
	default:
	}
	if err := c.validateKeyAPI(); err != nil {
		select {
		case <-exited:
			return nil
		default:
		}
		// Never send shutdown to an API address we did not start. Terminate only
		// our own child process if the repository's API file was redirected.
		_ = proc.Kill()
		<-exited
		return fmt.Errorf("Kubo API 无法验证，已停止本程序的 Kubo 进程：%w", err)
	}
	select {
	case <-exited:
		return nil
	default:
	}
	// A command that ensures a daemon could start a replacement during shutdown.
	err := postRPCAPI(c.ownedAPI, 5*time.Second, "/api/v0/shutdown", 64<<10, nil)
	select {
	case <-exited:
		return nil
	case <-time.After(10 * time.Second):
		_ = proc.Kill()
		<-exited
		if err == nil {
			err = errors.New("Kubo did not shut down cleanly")
		}
		return err
	}
}
