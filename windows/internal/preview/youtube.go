package preview

import (
	"fmt"
	stdhtml "html"
	"net/url"
	"regexp"
	"strings"
)

var (
	ytVideoIDPattern      = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	standaloneYTLinkRegex = regexp.MustCompile(`(?i)<p>\s*(?:<a\s+href="([^"]+)"[^>]*>[^<]*</a>|(https?://[^\s<]+))\s*</p>`)
	ytMarkdownLinkRegex   = regexp.MustCompile(`^!?\[([^\]]*)\]\(\s*<?([^)\s]+)>?(?:\s+"[^"]*")?\s*\)$`)
	ytIframeLineRegex     = regexp.MustCompile(`(?is)^<iframe\b([^>]*)>\s*</iframe>$`)
	ytIframeSrcRegex      = regexp.MustCompile(`(?i)\bsrc\s*=\s*(?:"([^"]+)"|'([^']+)')`)
	ytIframeTitleRegex    = regexp.MustCompile(`(?i)\btitle\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// YouTubeSegment is either plain Markdown text or a standalone YouTube embed block.
type YouTubeSegment struct {
	IsYouTube bool
	Content   string
	VideoID   string
	WatchURL  string
	Title     string
}

// ExtractYouTubeID returns the validated 11-character YouTube video ID if raw
// is a supported YouTube watch, short, embed, live, or youtu.be URL.
func ExtractYouTubeID(raw string) (string, bool) {
	cleaned := strings.TrimSpace(stdhtml.UnescapeString(raw))
	if strings.HasPrefix(cleaned, "//") {
		cleaned = "https:" + cleaned
	}
	u, err := url.Parse(cleaned)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	var id string
	switch host {
	case "youtu.be", "www.youtu.be":
		id = strings.Trim(u.Path, "/")
		if idx := strings.IndexByte(id, '/'); idx >= 0 {
			id = id[:idx]
		}
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com",
		"youtube-nocookie.com", "www.youtube-nocookie.com":
		switch {
		case u.Path == "/watch":
			id = u.Query().Get("v")
		case strings.HasPrefix(u.Path, "/shorts/"):
			id = firstPathSegment(strings.TrimPrefix(u.Path, "/shorts/"))
		case strings.HasPrefix(u.Path, "/embed/"):
			id = firstPathSegment(strings.TrimPrefix(u.Path, "/embed/"))
		case strings.HasPrefix(u.Path, "/live/"):
			id = firstPathSegment(strings.TrimPrefix(u.Path, "/live/"))
		case strings.HasPrefix(u.Path, "/v/"):
			id = firstPathSegment(strings.TrimPrefix(u.Path, "/v/"))
		}
	default:
		return "", false
	}
	if !ytVideoIDPattern.MatchString(id) {
		return "", false
	}
	return id, true
}

func firstPathSegment(s string) string {
	s = strings.TrimPrefix(s, "/")
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		return s[:idx]
	}
	return s
}

// ExtractStandaloneYouTubeLine parses a single trimmed Markdown line representing
// a bare YouTube URL, angle-bracket autolink, Markdown link/image pointing to
// YouTube, or an official YouTube <iframe> embed snippet.
func ExtractStandaloneYouTubeLine(line string) (id, watchURL, title string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return "", "", "", false
	}

	// 1. Official YouTube <iframe> embed snippet.
	if m := ytIframeLineRegex.FindStringSubmatch(trimmed); m != nil {
		attrs := m[1]
		srcMatch := ytIframeSrcRegex.FindStringSubmatch(attrs)
		if srcMatch == nil {
			return "", "", "", false
		}
		rawSrc := srcMatch[1]
		if rawSrc == "" {
			rawSrc = srcMatch[2]
		}
		vid, valid := ExtractYouTubeID(rawSrc)
		if !valid {
			return "", "", "", false
		}
		if tm := ytIframeTitleRegex.FindStringSubmatch(attrs); tm != nil {
			title = strings.TrimSpace(stdhtml.UnescapeString(tm[1]))
			if title == "" {
				title = strings.TrimSpace(stdhtml.UnescapeString(tm[2]))
			}
		}
		return vid, "https://www.youtube.com/watch?v=" + vid, title, true
	}

	// 2. Markdown link or image syntax: [title](url) or ![title](url).
	if m := ytMarkdownLinkRegex.FindStringSubmatch(trimmed); m != nil {
		vid, valid := ExtractYouTubeID(m[2])
		if !valid {
			return "", "", "", false
		}
		t := strings.TrimSpace(m[1])
		if t != "" {
			if _, isURL := ExtractYouTubeID(t); isURL {
				t = ""
			}
		}
		return vid, "https://www.youtube.com/watch?v=" + vid, t, true
	}

	// 3. Bare URL or <https://...> autolink.
	candidate := trimmed
	if strings.HasPrefix(candidate, "<") && strings.HasSuffix(candidate, ">") && len(candidate) > 2 {
		candidate = strings.TrimSpace(candidate[1 : len(candidate)-1])
	}
	if strings.ContainsAny(candidate, " \t") {
		return "", "", "", false
	}
	vid, valid := ExtractYouTubeID(candidate)
	if !valid {
		return "", "", "", false
	}
	return vid, "https://www.youtube.com/watch?v=" + vid, "", true
}

// SplitMarkdownYouTube splits Markdown into plain Markdown segments and
// standalone YouTube embed segments while leaving fenced code blocks untouched.
func SplitMarkdownYouTube(md string) []YouTubeSegment {
	md = strings.ReplaceAll(md, "\r\n", "\n")
	// Encoded links can still contain a YouTube hostname after HTML unescaping.
	if strings.TrimSpace(md) == "" {
		return nil
	}
	if !strings.Contains(md, "youtu") && !strings.ContainsAny(md, "YOUT&%") {
		return []YouTubeSegment{{Content: md}}
	}
	lines := strings.Split(md, "\n")
	var (
		segs      []YouTubeSegment
		buf       []string
		inFence   bool
		fenceChar byte
		fenceLen  int
	)
	flush := func() {
		if len(buf) == 0 {
			return
		}
		text := strings.Join(buf, "\n")
		buf = nil
		if strings.TrimSpace(text) != "" {
			segs = append(segs, YouTubeSegment{Content: text})
		}
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if ch, n, isFence := parseFencePrefix(trimmed); isFence {
				inFence, fenceChar, fenceLen = true, ch, n
				buf = append(buf, line)
				continue
			}
			if id, watchURL, title, ok := ExtractStandaloneYouTubeLine(trimmed); ok {
				flush()
				segs = append(segs, YouTubeSegment{
					IsYouTube: true,
					VideoID:   id,
					WatchURL:  watchURL,
					Title:     title,
				})
				continue
			}
			buf = append(buf, line)
			continue
		}
		buf = append(buf, line)
		if isClosingFence(trimmed, fenceChar, fenceLen) {
			inFence = false
		}
	}
	flush()
	return segs
}

func parseFencePrefix(trimmed string) (byte, int, bool) {
	if len(trimmed) < 3 {
		return 0, 0, false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return 0, 0, false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0, false
	}
	return ch, n, true
}

func isClosingFence(trimmed string, fenceChar byte, fenceLen int) bool {
	if len(trimmed) < fenceLen {
		return false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == fenceChar {
		n++
	}
	return n >= fenceLen && strings.TrimSpace(trimmed[n:]) == ""
}

// RenderYouTubeEmbedHTML renders a responsive privacy-enhanced YouTube iframe
// with a subtle non-interactive "#YouTube" video header for a validated
// 11-character video ID.
func RenderYouTubeEmbedHTML(id, title string) string {
	if !ytVideoIDPattern.MatchString(id) {
		return ""
	}
	iframeTitle := strings.TrimSpace(title)
	if iframeTitle == "" {
		iframeTitle = "YouTube video player"
	}
	headerExtra := ""
	if trimmed := strings.TrimSpace(title); trimmed != "" {
		headerExtra = fmt.Sprintf(`<span style="opacity:0.55;">·</span><span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">%s</span>`, stdhtml.EscapeString(trimmed))
	}
	return fmt.Sprintf(
		`<figure class="planet-youtube-embed" style="margin:18px 0;padding:0;border:1px solid var(--border-color,rgba(128,128,128,0.22));border-radius:10px;overflow:hidden;"><div class="planet-youtube-badge" aria-hidden="true" style="display:flex;align-items:center;gap:6px;padding:7px 12px;font-size:12px;line-height:1.2;color:var(--foreground-secondary-color,#666);border-bottom:1px solid var(--border-color,rgba(128,128,128,0.18));user-select:none;"><span style="width:6px;height:6px;border-radius:999px;background:#ff3b30;flex:none;display:inline-block;"></span><span style="font-weight:600;letter-spacing:0.01em;">#YouTube</span>%s</div><div style="position:relative;padding-bottom:56.25%%;height:0;overflow:hidden;background:#141519;"><iframe src="https://www.youtube-nocookie.com/embed/%s" title="%s" style="position:absolute;top:0;left:0;width:100%%;height:100%%;border:0;" loading="lazy" referrerpolicy="strict-origin-when-cross-origin" allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture" allowfullscreen></iframe></div></figure>`,
		headerExtra,
		id,
		stdhtml.EscapeString(iframeTitle),
	)
}

// EmbedYouTubeLinks converts standalone paragraph YouTube URLs in rendered HTML
// into responsive privacy-enhanced iframe embeds.
func EmbedYouTubeLinks(renderedHTML string) string {
	return standaloneYTLinkRegex.ReplaceAllStringFunc(renderedHTML, func(match string) string {
		subs := standaloneYTLinkRegex.FindStringSubmatch(match)
		rawURL := ""
		if len(subs) > 1 && subs[1] != "" {
			rawURL = subs[1]
		} else if len(subs) > 2 {
			rawURL = subs[2]
		}
		id, ok := ExtractYouTubeID(rawURL)
		if !ok {
			return match
		}
		return RenderYouTubeEmbedHTML(id, "")
	})
}
