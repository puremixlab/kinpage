package nativeui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/feeds"
	"windows/internal/ipfs"
	"windows/internal/siteimage"
	"windows/internal/store"
)

func mustPresetAvatar(t *testing.T, key string) string {
	t.Helper()
	pngB64, err := siteimage.PresetAvatarPNG(key)
	if err != nil {
		t.Fatalf("load preset avatar %q: %v", key, err)
	}
	return pngB64
}

func savePNG(t *testing.T, dir, name string, tt *ui.Tester) {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatalf("nil image for %s", name)
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode %s: %v", name, err)
	}
}

func TestNativeUIRenderSnapshots(t *testing.T) {
	outDir := os.Getenv("PLANET_SNAPSHOT_DIR")
	if outDir == "" {
		t.Skip("set PLANET_SNAPSHOT_DIR to dump rendered PNG snapshots")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{
			{ID: "s1", Name: "山野通信", AvatarPNG: mustPresetAvatar(t, "fern"), Created: now.AddDate(0, -1, 0), LastPublished: &now},
			{ID: "s2", Name: "设计观察", AvatarPNG: mustPresetAvatar(t, "fox"), Created: now.AddDate(0, -2, 0)},
			{ID: "s3", Name: "生活里的小记录", AvatarPNG: mustPresetAvatar(t, "tea"), Created: now.AddDate(0, -3, 0)},
		},
		articles: []store.Article{
			{
				ID: "a1", SiteID: "s1", Title: "一封写给秋天的信",
				Content: "傍晚沿河走了半小时。风从芦苇间穿过去，水面把天色留得比岸边久一点。\n\n## 记下来的几句话\n\n- 先把草稿留在本地，不必急着公开\n- 确认排版无误后，再一键发布到 IPFS\n\n```go\nfmt.Println(\"Hello Planet\")\n```",
				Created: now.AddDate(0, 0, -2), Modified: now.AddDate(0, 0, -1),
			},
			{
				ID: "a2", SiteID: "s2", Title: "少一点装饰，多一点内容",
				Content: "界面里的安静感，来自克制的层级与清晰的留白。",
				Created: now.AddDate(0, 0, -4), Modified: now.AddDate(0, 0, -3),
			},
		},
		drafts: []store.Draft{
			{
				ID: "d1", SiteID: "s1", Title: "把散落的想法，慢慢写成一篇文章",
				Content: "傍晚收工后翻了翻这周记下的几条短句。\n\n- 先把草稿留在本地，不必急着公开\n- 配上一两张随手拍的照片或插图\n- 确认排版无误后，再一键发布到 IPFS\n\n写作工具最好的状态，就是打开就能直接开始写。",
				Created: now.AddDate(0, 0, -1), Modified: now,
			},
		},
		subscriptions: []store.Subscription{
			{
				URL: "https://river.example/rss",
				Feed: feeds.Feed{
					Title:   "沿途手记",
					IconPNG: mustPresetAvatar(t, "boat"),
					Items: []feeds.Item{
						{
							Key:       "sub-1",
							Title:     "在河边留一页空白",
							Published: "2026/11/19",
							Content:   "<p>傍晚沿河走了半小时。风从芦苇间穿过去，水面把天色留得比岸边久一点。回家先记下这段光线，剩下的想法等明天再写。</p><p>散步时不用急着找一个题目。把记得的声音和颜色写下来，就已经足够了。</p>",
						},
						{
							Key:       "sub-2",
							Title:     "窗边的第一杯茶",
							Published: "2026/11/18",
							Content:   "<p>雨还没停，先给自己泡一杯茶。</p>",
						},
					},
				},
			},
		},
		activity: []store.DailyActivity{
			{Date: now.Format("2006-01-02"), Articles: 2, Drafts: 1},
			{Date: now.AddDate(0, 0, -1).Format("2006-01-02"), Articles: 1, Drafts: 2},
			{Date: now.AddDate(0, 0, -3).Format("2006-01-02"), Articles: 3, Drafts: 0},
		},
	}

	app := New(backend)
	tt := ui.NewTester(app.View, 1360, 860)
	// Simulate Windows hidden titlebar right inset (min/max/close buttons ~138px).
	tt.SetTitleBar(ui.TitleBar{Height: 42, Right: 138})
	tt.Frame()
	savePNG(t, outDir, "01-dashboard.png", tt)

	app.selectSite("s1")
	tt.Frame()
	savePNG(t, outDir, "02-site-reader.png", tt)

	app.openDraft(backend.drafts[0])
	tt.Frame()
	savePNG(t, outDir, "03-editor.png", tt)

	app.openSubscriptionView(viewSubscription, "https://river.example/rss")
	tt.Frame()
	savePNG(t, outDir, "04-subscription.png", tt)

	// Dark mode site reader snapshot.
	app.selectSite("s1")
	tt.SetDark(true)
	tt.Frame()
	savePNG(t, outDir, "05-site-reader-dark.png", tt)

	// Light mode macSheet snapshot.
	tt.SetDark(false)
	app.createSiteOpen = true
	tt.Frame()
	savePNG(t, outDir, "06-sheet-create-site.png", tt)
	app.createSiteOpen = false

	// IPFS status popover snapshot (realistic online Kubo metrics).
	backend.ipfsStatus = ipfs.KuboStatus{
		Running: true, Online: true, Peers: 56,
		Version: "0.43.2", Gateway: "http://127.0.0.1:61976",
		RateIn: 65466.5, RateOut: 2311.7,
	}
	backend.ipfsRepoSize = 49859789
	app.openIPFSModal()
	tt.Frame()
	savePNG(t, outDir, "07-ipfs-popover.png", tt)
	app.ipfsModal.open = false
	backend.ipfsStatus = ipfs.KuboStatus{}
	backend.ipfsRepoSize = 0
	tt.Frame()
	tt.Advance(300 * time.Millisecond)

	// Left-rail docked Settings popover snapshot.
	app.settingsPopoverOpen = true
	tt.Frame()
	savePNG(t, outDir, "07b-settings-popover.png", tt)
	app.settingsPopoverOpen = false
	tt.Frame()
	tt.Advance(300 * time.Millisecond)

	// Site settings two-column macOS Preferences sheet snapshot.
	app.openSiteSettings(backend.sites[0])
	tt.Frame()
	savePNG(t, outDir, "08-sheet-site-settings.png", tt)
	app.siteSettings.open = false

	// System tools two-column macOS Preferences sheet snapshot.
	app.openToolsModal(toolsTabPlugins)
	tt.Frame()
	savePNG(t, outDir, "09-sheet-tools.png", tt)
	app.toolsModal.open = false

	// Unified Site Settings -> Templates tab snapshot.
	app.openIntegrationsModal(backend.sites[0])
	tt.Frame()
	savePNG(t, outDir, "10-sheet-integrations.png", tt)
	app.siteSettings.open = false
	app.integrations.open = false

	// Dashboard dark mode + Writing Achievements sheet snapshots.
	app.mode = viewOverview
	tt.SetDark(true)
	tt.Frame()
	savePNG(t, outDir, "11-dashboard-dark.png", tt)

	tt.SetDark(false)
	app.badgeWallOpen = true
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	savePNG(t, outDir, "12-sheet-badge-wall.png", tt)

	tt.SetDark(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	savePNG(t, outDir, "13-sheet-badge-wall-dark.png", tt)
	app.badgeWallOpen = false

	// Weekly and Monthly heatmap mode snapshots.
	tt.SetDark(false)
	app.activityMode = activityModeWeekly
	tt.Frame()
	savePNG(t, outDir, "14-dashboard-weekly.png", tt)

	app.activityMode = activityModeMonthly
	tt.Frame()
	savePNG(t, outDir, "15-dashboard-monthly.png", tt)
	app.activityMode = activityModeDaily
	app.siteSettings.open = false

	// Dark mode site settings sheet snapshot.
	tt.SetDark(true)
	app.openSiteSettings(backend.sites[0])
	tt.Frame()
	savePNG(t, outDir, "11-sheet-site-settings-dark.png", tt)
	app.siteSettings.open = false
	app.mode = viewOverview
	tt.Frame()
	savePNG(t, outDir, "12-dashboard-dark.png", tt)

	// Writing Desk darkroom cover hover snapshots (light & dark).
	if rect, ok := tt.Find("一封写给秋天的信"); ok {
		tt.SetDark(false)
		tt.Move(rect.X+rect.W/2, rect.Y+rect.H/2)
		tt.Frame()
		tt.Advance(320 * time.Millisecond)
		tt.Frame()
		savePNG(t, outDir, "16-dashboard-hover-light.png", tt)

		tt.SetDark(true)
		tt.Move(rect.X+rect.W/2, rect.Y+rect.H/2)
		tt.Frame()
		tt.Advance(320 * time.Millisecond)
		tt.Frame()
		savePNG(t, outDir, "17-dashboard-hover-dark.png", tt)
	}

	// Global top-toolbar publish status capsule snapshots (light dashboard & dark site reader).
	app.publicationJobs = []store.PublishJob{
		{Task: store.PublishTask{SiteID: "s1", SiteName: "山野通信", Status: store.PublishPublishing}, Stage: 1},
		{Task: store.PublishTask{SiteID: "s2", SiteName: "设计观察", Status: store.PublishAccepted}},
	}
	tt.SetDark(false)
	tt.Move(0, 0)
	app.mode = viewOverview
	tt.Frame()
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	savePNG(t, outDir, "18-publishing-dashboard-light.png", tt)

	tt.SetDark(true)
	app.selectSite("s1")
	tt.Frame()
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	savePNG(t, outDir, "19-publishing-site-dark.png", tt)
	app.publicationJobs = nil
}

func readmeDemoActivity(now time.Time) []store.DailyActivity {
	var out []store.DailyActivity
	for d := 0; d < 98; d++ {
		if (d*7+3)%5 == 0 || (d%4 == 0 && d < 60) {
			articles := 1
			drafts := 0
			if d%3 == 0 {
				articles = 2
			}
			if d%6 == 0 {
				drafts = 1
			}
			out = append(out, store.DailyActivity{
				Date:     now.AddDate(0, 0, -d).Format("2006-01-02"),
				Articles: articles,
				Drafts:   drafts,
			})
		}
	}
	return out
}

func TestGenerateReadmeScreenshots(t *testing.T) {
	rootDir := os.Getenv("PLANET_README_SCREENSHOTS_DIR")
	if rootDir == "" {
		t.Skip("set PLANET_README_SCREENSHOTS_DIR to regenerate README screenshots")
	}
	enDir := filepath.Join(rootDir, "en")
	if err := os.MkdirAll(enDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", enDir, err)
	}

	now := time.Now()
	avFern := mustPresetAvatar(t, "fern")
	avFox := mustPresetAvatar(t, "fox")
	avTea := mustPresetAvatar(t, "tea")
	avBoat := mustPresetAvatar(t, "boat")
	activity := readmeDemoActivity(now)

	type localeCase struct {
		outDir  string
		locale  Locale
		backend *fakeBackend
	}
	cases := []localeCase{
		{
			outDir: rootDir,
			locale: LocaleZhCN,
			backend: &fakeBackend{
				ipfsStatus: ipfs.KuboStatus{Running: true, Online: true, Peers: 18},
				sites: []store.Site{
					{ID: "s1", Name: "山野通信", AvatarPNG: avFern, Created: now.AddDate(0, -2, 0), LastPublished: &now, LastPublishedCID: "bafybeigdemo", ContentRevision: 1, PublishedRevision: 1},
					{ID: "s2", Name: "设计观察", AvatarPNG: avFox, Created: now.AddDate(0, -3, 0)},
					{ID: "s3", Name: "生活里的小记录", AvatarPNG: avTea, Created: now.AddDate(0, -4, 0)},
				},
				articles: []store.Article{
					{
						ID: "a1", SiteID: "s1", Title: "一封写给秋天的信",
						Content: "傍晚沿河走了半小时。风从芦苇间穿过去，水面把天色留得比岸边久一点。记下来的几句话。",
						Created: now.AddDate(0, 0, -1), Modified: now.AddDate(0, 0, -1),
					},
					{
						ID: "a2", SiteID: "s2", Title: "少一点装饰，多一点内容",
						Content: "界面里的安静感，来自克制的层级、清晰的留白与可预期的交互反馈。",
						Created: now.AddDate(0, 0, -3), Modified: now.AddDate(0, 0, -3),
					},
					{
						ID: "a3", SiteID: "s3", Title: "把本地写作重新交给自己",
						Content: "所有草稿与附件都留在本地磁盘里，发布到 IPFS 只在点击发布的那一刻发生。",
						Created: now.AddDate(0, 0, -6), Modified: now.AddDate(0, 0, -6),
					},
				},
				drafts: []store.Draft{
					{
						ID: "d1", SiteID: "s1", Title: "把散落的想法，慢慢写成一篇文章",
						Content: "傍晚收工后翻了翻这周记下的几条短句。\n\n- 先把草稿留在本地，不必急着公开\n- 配上一两张随手拍的照片或插图\n- 确认排版无误后，再一键发布到 IPFS\n\n写作工具最好的状态，就是打开就能直接开始写。",
						Tags:    map[string]string{"writing": "写作", "local-first": "本地优先"},
						Created: now, Modified: now,
					},
				},
				subscriptions: []store.Subscription{
					{
						URL: "https://river.example/rss",
						Feed: feeds.Feed{
							Title:   "沿途手记",
							IconPNG: avBoat,
							Items: []feeds.Item{
								{
									Key:       "sub-1",
									Title:     "在河边留一页空白",
									Published: now.AddDate(0, 0, -1).Format("2006/01/02"),
									Content:   "<p>傍晚沿河走了半小时。风从芦苇间穿过去，水面把天色留得比岸边久一点。回家先记下这段光线，剩下的想法等明天再写。</p><p>散步时不用急着找一个题目。把记得的声音和颜色写下来，就已经足够了。</p>",
								},
								{
									Key:       "sub-2",
									Title:     "窗边的第一杯茶",
									Published: now.AddDate(0, 0, -3).Format("2006/01/02"),
									Content:   "<p>雨还没停，先给自己泡一杯茶。</p>",
								},
							},
						},
					},
				},
				activity: activity,
			},
		},
		{
			outDir: enDir,
			locale: LocaleEn,
			backend: &fakeBackend{
				ipfsStatus: ipfs.KuboStatus{Running: true, Online: true, Peers: 18},
				sites: []store.Site{
					{ID: "s1", Name: "Field Notes", AvatarPNG: avFern, Created: now.AddDate(0, -2, 0), LastPublished: &now, LastPublishedCID: "bafybeigdemo", ContentRevision: 1, PublishedRevision: 1},
					{ID: "s2", Name: "Design Craft", AvatarPNG: avFox, Created: now.AddDate(0, -3, 0)},
					{ID: "s3", Name: "Small Moments", AvatarPNG: avTea, Created: now.AddDate(0, -4, 0)},
				},
				articles: []store.Article{
					{
						ID: "a1", SiteID: "s1", Title: "A Letter Written for Autumn",
						Content: "Walked along the river for half an hour at dusk. Wind moved through the reeds while the water held the evening light a little longer than the shore.",
						Created: now.AddDate(0, 0, -1), Modified: now.AddDate(0, 0, -1),
					},
					{
						ID: "a2", SiteID: "s2", Title: "Less Chrome, More Content",
						Content: "Calmness in an interface comes from restrained hierarchy, generous breathing room, and predictable interaction.",
						Created: now.AddDate(0, 0, -3), Modified: now.AddDate(0, 0, -3),
					},
					{
						ID: "a3", SiteID: "s3", Title: "Owning Your Local Writing Desk",
						Content: "Every draft and attachment stays on your local disk until you explicitly choose to publish to IPFS.",
						Created: now.AddDate(0, 0, -6), Modified: now.AddDate(0, 0, -6),
					},
				},
				drafts: []store.Draft{
					{
						ID: "d1", SiteID: "s1", Title: "Turning Scattered Notes into an Essay",
						Content: "Reviewed a few lines jotted down over the week after wrapping up work.\n\n- Keep drafts private on disk until ready\n- Pair the post with a photo or diagram\n- Publish to IPFS in one click when ready\n\nThe best writing desk gets out of your way the moment you open it.",
						Tags:    map[string]string{"writing": "Writing", "local-first": "Local-First"},
						Created: now, Modified: now,
					},
				},
				subscriptions: []store.Subscription{
					{
						URL: "https://river.example/rss",
						Feed: feeds.Feed{
							Title:   "Riverside Dispatch",
							IconPNG: avBoat,
							Items: []feeds.Item{
								{
									Key:       "sub-1",
									Title:     "Leaving a Blank Page by the River",
									Published: now.AddDate(0, 0, -1).Format("2006/01/02"),
									Content:   "<p>Walked along the river for half an hour at dusk. Wind moved through the reeds while the water held the evening light a little longer than the shore.</p><p>No need to rush a headline on a walk. Writing down the light and sound is already enough.</p>",
								},
								{
									Key:       "sub-2",
									Title:     "First Cup of Tea by the Window",
									Published: now.AddDate(0, 0, -3).Format("2006/01/02"),
									Content:   "<p>Rain still falling outside; brewed a warm cup first.</p>",
								},
							},
						},
					},
				},
				activity: activity,
			},
		},
	}

	for _, tc := range cases {
		app := New(tc.backend)
		app.locale = tc.locale
		tt := ui.NewTester(app.View, 1360, 860)
		tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138})

		renderPair := func(base string) {
			tt.SetDark(false)
			tt.Frame()
			tt.Advance(260 * time.Millisecond)
			tt.Frame()
			savePNG(t, tc.outDir, base+".png", tt)

			tt.SetDark(true)
			tt.Frame()
			tt.Advance(260 * time.Millisecond)
			tt.Frame()
			savePNG(t, tc.outDir, base+"-dark.png", tt)
		}

		// 1. Dashboard (Writing Desk)
		app.mode = viewOverview
		renderPair("workspace-dashboard")

		// 2. Writing Achievements showcase
		app.badgeWallOpen = true
		renderPair("writing-achievements")
		app.badgeWallOpen = false

		// 3. Global Settings
		app.openToolsModal(toolsTabGeneral)
		renderPair("settings")
		app.toolsModal.open = false

		// 4. Subscription Reader
		app.openSubscriptionView(viewSubscription, "https://river.example/rss")
		renderPair("subscription-reader")

		// 5. Markdown Editor (Write mode)
		app.selectSite("s1")
		app.openDraft(tc.backend.drafts[0])
		app.editorPaneMode = 0
		renderPair("writing-editor")

		// 6. Markdown Editor (Split mode with metadata bar)
		app.editorPaneMode = editorPaneSplit
		renderPair("writing-metadata")

		// 7. Writing Year in Review
		app.mode = viewOverview
		app.editing = false
		app.yearReviewOpen = true
		renderPair("year-review")
		app.yearReviewOpen = false

		// 8. Empty Dashboard (zh-CN guide)
		if tc.locale == LocaleZhCN {
			emptyApp := New(&fakeBackend{})
			emptyApp.locale = LocaleZhCN
			emptyTT := ui.NewTester(emptyApp.View, 1360, 860)
			emptyTT.SetTitleBar(ui.TitleBar{Height: 44, Right: 138})
			emptyTT.SetDark(false)
			emptyTT.Frame()
			emptyTT.Advance(260 * time.Millisecond)
			emptyTT.Frame()
			savePNG(t, tc.outDir, "workspace-dashboard-empty.png", emptyTT)
		}
	}
}
