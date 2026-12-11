package appplugin

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func needsPublicDNS(host string, addresses []netip.Addr) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if _, err := netip.ParseAddr(host); err == nil || len(addresses) == 0 {
		return false
	}
	if !strings.Contains(host, ".") || strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".home.arpa") {
		return false
	}
	for _, address := range addresses {
		if !syntheticDNSRange.Contains(address.Unmap()) {
			return false
		}
	}
	return true
}

// A TUN DNS proxy can return only synthetic addresses. Resolve the hostname
// over HTTPS and connect to a validated public answer, never to the fake IP.
func resolvePublicDNS(ctx context.Context, host string) ([]netip.Addr, error) {
	name, err := dnsmessage.NewName(strings.ToLower(strings.TrimSuffix(host, ".")) + ".")
	if err != nil {
		return nil, err
	}
	transport := &http.Transport{MaxResponseHeaderBytes: 32 << 10}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport, Timeout: 4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	for _, recordType := range []dnsmessage.Type{dnsmessage.TypeA, dnsmessage.TypeAAAA} {
		question := dnsmessage.Question{Name: name, Class: dnsmessage.ClassINET, Type: recordType}
		addresses, err := queryPublicDNS(ctx, client, question)
		if err != nil || len(addresses) != 0 {
			return addresses, err
		}
	}
	return nil, errors.New("no public DNS answer")
}

func queryPublicDNS(ctx context.Context, client *http.Client, question dnsmessage.Question) ([]netip.Addr, error) {
	query := dnsmessage.Message{Header: dnsmessage.Header{RecursionDesired: true}, Questions: []dnsmessage.Question{question}}
	wire, err := query.Pack()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://1.1.1.1/dns-query", bytes.NewReader(wire))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/dns-message")
	req.Header.Set("Content-Type", "application/dns-message")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("public DNS request was refused")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65536))
	if err != nil {
		return nil, err
	}
	return publicDNSAnswers(body, question)
}

func publicDNSAnswers(body []byte, question dnsmessage.Question) ([]netip.Addr, error) {
	var reply dnsmessage.Message
	if err := reply.Unpack(body); err != nil || !reply.Response || reply.Truncated ||
		reply.ID != 0 || reply.RCode != dnsmessage.RCodeSuccess || len(reply.Questions) != 1 || reply.Questions[0] != question {
		return nil, errors.New("invalid public DNS reply")
	}
	var addresses []netip.Addr
	for _, answer := range reply.Answers {
		var ip netip.Addr
		switch record := answer.Body.(type) {
		case *dnsmessage.AResource:
			ip = netip.AddrFrom4(record.A)
		case *dnsmessage.AAAAResource:
			ip = netip.AddrFrom16(record.AAAA)
		default:
			continue
		}
		if !publicAddress(ip) {
			return nil, errors.New("public article address required")
		}
		addresses = append(addresses, ip)
	}
	return addresses, nil
}
