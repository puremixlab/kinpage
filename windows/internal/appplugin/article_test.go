package appplugin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func TestArticleURLAndPublicNetworkBoundary(t *testing.T) {
	got, err := ArticleURL("https://EXAMPLE.org:443/story?id=3#top")
	if err != nil || got != "https://example.org/story?id=3" {
		t.Fatalf("normalized article URL = %q, %v", got, err)
	}
	for _, input := range []string{"file:///tmp/story", "https://user@example.org", "https://example.org:8080/story"} {
		if _, err := ArticleURL(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	for _, input := range []string{"127.0.0.1", "192.168.1.1", "100.64.0.1", "169.254.169.254", "::ffff:127.0.0.1", "64:ff9b::a00:1", "2001:db8::1"} {
		if publicAddress(netip.MustParseAddr(input)) {
			t.Errorf("accepted non-public address %s", input)
		}
	}
	if !publicAddress(netip.MustParseAddr("1.1.1.1")) || !publicAddress(netip.MustParseAddr("2606:4700:4700::1111")) {
		t.Fatal("public addresses should be accepted")
	}
	localHTTP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("made a request to a local service")
	}))
	defer localHTTP.Close()
	if _, err := FetchArticle(context.Background(), localHTTP.URL); err == nil {
		t.Fatal("accepted a local address")
	}
	if _, err := dialPublic(context.Background(), "tcp", "127.0.0.1:80"); err == nil {
		t.Fatal("dialer accepted loopback")
	}
}

func TestParseArticleUsesEditorialContent(t *testing.T) {
	page := `<html><head><title>Site</title><meta property="og:title" content="把起草与校对分开"><meta name="author" content="作者"></head>
	<body><nav><p>Menus</p></nav><main><header><p>Banner</p></header><article>
	<p>先把想法<strong>写下来</strong>。</p><script>hidden</script><p>下一轮集中校对。</p>
	<aside><p>Advertisement</p></aside></article></main><footer><p>Site footer</p></footer></body></html>`
	result, err := parseArticle(strings.NewReader(page), "https://example.org/story")
	if err != nil || result.Title != "把起草与校对分开" || result.Author != "作者" ||
		result.Excerpt != "先把想法写下来。\n\n下一轮集中校对。" {
		t.Fatalf("article = %+v, %v", result, err)
	}
	if _, err := parseArticle(strings.NewReader("<nav><p>Only navigation</p></nav>"), "https://example.org"); err == nil {
		t.Fatal("navigation was treated as article text")
	}
}

func TestSyntheticDNSUsesOnlyPublicAnswers(t *testing.T) {
	fake := netip.MustParseAddr("198.18.2.101")
	private := netip.MustParseAddr("192.168.1.100")
	if !needsPublicDNS("example.org", []netip.Addr{fake}) ||
		needsPublicDNS(fake.String(), []netip.Addr{fake}) ||
		needsPublicDNS("device.local", []netip.Addr{fake}) ||
		needsPublicDNS("example.org", []netip.Addr{fake, private}) {
		t.Fatal("unexpected synthetic DNS classification")
	}
	question := dnsmessage.Question{Name: dnsmessage.MustNewName("example.org."), Class: dnsmessage.ClassINET, Type: dnsmessage.TypeA}
	message := dnsmessage.Message{
		Header: dnsmessage.Header{Response: true}, Questions: []dnsmessage.Question{question},
		Answers: []dnsmessage.Resource{{
			Header: dnsmessage.ResourceHeader{Name: question.Name, Class: question.Class},
			Body:   &dnsmessage.AResource{A: [4]byte{1, 1, 1, 1}},
		}},
	}
	wire, err := message.Pack()
	if err != nil {
		t.Fatal(err)
	}
	addresses, err := publicDNSAnswers(wire, question)
	if err != nil || len(addresses) != 1 || addresses[0].String() != "1.1.1.1" {
		t.Fatalf("public DNS addresses: %v, %v", addresses, err)
	}
	message.Answers[0].Body = &dnsmessage.AResource{A: private.As4()}
	wire, err = message.Pack()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := publicDNSAnswers(wire, question); err == nil {
		t.Fatal("private destination accepted from the public resolver")
	}
}
