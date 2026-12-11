# Changelog

User-facing changes are recorded here. Release entries use `MAJOR.MINOR.PATCH` with an optional SemVer prerelease suffix and an immutable Git tag containing `v` plus the complete version. Build metadata is not accepted. Earlier development snapshots are described in the [Windows guide](windows/README.md); this file does not reconstruct unverified release dates.

## [Unreleased]

### Added

- Add the native Idea Inbox plugin to the left navigation, labeled 灵感收集箱 in Simplified Chinese. Open the inbox directly to browse, capture, and delete ideas or turn them into drafts for a selected site.
- Manage built-in plugins in global Settings and open an enabled plugin's preferences from its row. AI Assistant and Tip Creator are off by default, Idea Inbox is on by default, and Publication Tasks stays available as a required plugin.

- Add a borderless Writing Desk daily calendar with 365 curated quotes, Chinese lunar dates and 24 solar terms, 16 hidden layout combinations behind a single shuffle button, and an external multi-style illustration loader (synced by `build:exe`).

### Changed

- Harmonize the Writing Desk activity heatmap (warm ink-drop dots and borderless serif Day/Week/Month tabs) with the daily calendar, remove the separate Continue Writing card so drafts appear directly in the article grid, and preserve the original draggable achievement medals.

### Fixed

- Update the IPFS indicator in the left navigation as soon as the local node starts, without opening its status panel.

### Security

- Rebuild bundled Kubo with Go 1.27.5 and updated Go networking and JOSE dependencies to address security advisories.

## [0.2.0] - 2026-12-08

### Added

- Attach one photo to a mobile draft and publish it with the article. The desktop includes the confirmed image in the site's verified snapshot.
- Added Mobile Remote in desktop Settings. Phones can scan a one-time pairing code, access the shared queue over an outbound relay connection, and have their access revoked from the desktop.
- Added a protected mobile workspace and a shared publish queue in the desktop library. Desktop and mobile can follow the same task, recover it after a disconnect, and share the article after publishing. A retried mobile operation reuses its original article and task.

### Changed

- Reuse unchanged pages, template assets, attachments, and generated thumbnails across site publications.
- Show the desktop window while the library loads, render only visible subscription rows, and compress draft videos in the background.
- Search a reusable article index and update subscription reading state without refreshing the full workspace.
- Reduce local Kubo processes and publish task polling. Cloudflare Pages uploads read file contents into memory only for missing assets.
- Persist library edits with a durable incremental journal between full snapshots.
- Refresh subscriptions in parallel, reuse unchanged feeds, and let users unfollow while the network request runs.
- Speed up site builds by reusing templates across pages within a build.
- Avoid rendering the same article twice in themed site builds and reuse navigation across article pages.
- Speed up repeated searches and related article lookups by reusing processed article text.
- Reuse article summaries when redrawing subscription lists so scrolling through many entries is lighter.
- Reuse document parsing while reading or previewing Markdown, and save split widths after the resize settles.
- Moved the remote publishing relay and its Docker deployment configuration to the standalone [kin-remote](https://github.com/puremixlab/kin-remote).
- Redesigned the eight Kinpage built-in templates (v2: Gazette, Folio, Notebook, Dispatch, Revision, Airwaves, Waypoint, and Linkshelf) with distinct headers and list layouts, and refined shared typography, code blocks, tables, pagination, archive/topic views, dark mode, and print styles. Existing sites keep their installed v1 template until re-applied.
- Polished the five upstream built-in templates (Plain, 8-bit, Grid, Platinum, and Sepia) for dark mode, code/table readability, keyboard focus rings, mobile layout, and link wrapping while preserving their original designs and verification compatibility.

### Fixed

- Full site rebuilds replace the generated output after a successful build, clearing obsolete articles and template assets.
- Quick Rebuild updates the homepage, pagination, template assets, and Sepia settings, and removes obsolete pagination files.
- Recover the local Kubo daemon after it exits unexpectedly and close the desktop without waiting on a consumed exit notification.
- Verify that library journal entries belong to the current snapshot, and recover interrupted appends when reopening.
- Use the latest Local API settings after saving credentials and show the current subscription when a manual refresh overlaps with a newer update.
- Preserve the last workspace selection while the library loads, apply the saved subscription order immediately, and cancel background video compression when its attachment or draft is removed or published.
- Share published articles through the site's IPNS address when available, including after Kinpin verifies the publication.
- Generated `_grid.jpg` / `_grid.png` thumbnails (including WebP and derived hero images) during site publication so Grid homepage photo tiles render instead of appearing blank.
- Moved deleted site articles to Trash so they can be restored with their body and attachments or permanently deleted, instead of hard-deleting immediately.
- Grouped unpublished site articles under a dedicated Pending Publish section with live queued, publishing, and failed status badges based on actual published revisions.
- Prevented unmodified in-flight articles from creating duplicate publish tasks or overwriting their modified timestamp, and validated article titles before saving a draft on publish.
- Defaulted site-toolbar Quick Post to the active site, aligned Writing Desk All and single-site draft filtering (including showing the Drafts filter with one draft), added explicit labels for site/editor/global-settings actions, and clarified the scope of hiding all floating Writing Desk badges.

## [0.1.10] - 2026-12-04

### Changed

- Redesigned Writing Desk article cards as gallery covers resting on shelf ledges.

### Fixed

- Kept square site avatars uncropped in Site Settings and synchronized avatar assets across generated static sites.
- Parsed YouTube embeds and thumbnail links in subscription HTML for native reader rendering.

## [0.1.9] - 2026-12-04

### Added

- Added `eth.limo` for ENS site links. When selected, raw IPNS and CID links use `ethna.me`.

### Changed

- Reduced Windows installer and MSIX package sizes by ~22 MB (~33%) by stripping debug symbols (`-s -w`) from the bundled Kubo binary and optimizing embedded preset avatar and scaled achievement PNG assets.
- Made `ethna.me` the default public IPFS gateway.
- Added a persistent top-toolbar publish status capsule with live stage reporting, restrained character-wave motion (respecting Reduced Motion), a spinning in-place publish button, and sidebar publishing/queued site badges while async site publication runs.
- Upgraded Telegram channel/group push summaries to formatted HTML (`parse_mode: "HTML"`), preserving headings, bold/italic/strikethrough/underline, inline code and code blocks, blockquotes, lists, links, and `#YouTube` video previews with tag-safe truncation.

### Fixed

- App Logs in Global Settings now shows Kinpage startup and IPFS and Local API lifecycle diagnostics for the current session.
- Connected the publishing node directly to Kinpin over secure WebSocket during site sync when the hosting server supports it.
- X and Telegram article links now use the selected public gateway with the site's bound ENS name or IPNS address. Sites with a regular custom domain link directly to it.
- Redesigned bound social links on built-in article templates (`Plain`, `Grid`, `Platinum`, `Sepia`, and `8-bit`) into styled in-layout colophons/link bars so published articles no longer fall back to unstyled bottom-left `.planet-social-extra` links.
- Offset the Writing Desk badge showcase close button below the hidden titlebar caption strip so it does not sit adjacent to or overlap the Windows window Close button.
- Fixed embedded YouTube video links and official YouTube `<iframe>` snippets across both generated static HTML pages and the local Native UI reader/editor preview, adding a `#YouTube` video badge header and 16:9 native video cards with async thumbnail loading.

### Removed

- Removed `dweb.link` and `ipfs.io` from public gateway settings. Saved selections for either gateway fall back to `ethna.me`.

## [0.1.8] - 2026-12-02

### Added

- Added ENS (`.eth`) binding controls to Site Settings -> Publish Behavior, with one-click `ipns://` Content Hash copy and IPNS display suffixed with the bound `.eth` name.
- Added native flowchart diagram rendering for `` ```flowchart `` and `` ```mermaid `` (`flowchart`/`graph`) blocks in article reading, editor preview, subscription reading views, and generated static HTML pages (as self-contained inline SVG).
- Added custom article slug editing directly in draft metadata so drafts can save and publish with a custom URL slug.
- Added multi-select batch attachment upload and drag-and-drop file upload directly onto the article editor, automatically listing uploaded files in draft attachments and inserting Markdown references.
- Added Kinpin (Kinpage Hosting `/api/v1`) integration alongside Filebase in Site Settings -> External Services, with encrypted local credential storage, connection/token verification (`/healthz` and `/api/v1/sites`), automatic registration and sync after IPNS publication, status/CID verification, and hosted/snapshot URL sharing.
- Added `ethna.me` (`https://ethna.me`) as a public gateway option supporting `<name>.ethna.me` for `.eth` ENS names and `https://ethna.me/ipns/...` / `/ipfs/...` paths.
- Added top-right sidebar action buttons (More, Outline, Show Tabs) to the site article reader; clicking Outline opens a right-side table of contents tree with live scroll-position heading highlight, click-to-jump navigation, reading progress indicator, and estimated reading time.
- Added the matching floating outline card (top-right action buttons, `└` heading tree, live scrollspy highlight, click-to-jump, hatched reading progress bar, and estimated read time) to generated static site article HTML pages across both default and custom/builtin templates.
- Added `bun run build:exe` (`windows/scripts/build-exe.ps1`) to quickly package `Kinpage.exe` and its runtime resources without building the full NSIS installer.

### Changed

- Sorted site article lists in reverse chronological order (newest first), while keeping pinned articles at the top.
- Automatically trigger background site publication after clicking Publish on an article draft, eliminating the extra manual Publish Site step.
- Removed `dWebServices.xyz` configuration UI and post-publish sync checks from Site Settings -> External Services.
- Sped up `bun run build` by skipping MyGo's unused default NSIS installer when NSIS 3.13 is cached, deduplicating NSIS payload extraction into a single compression pass, and caching verified Kubo builds in `prepare-kubo.ps1`.

### Fixed

- Promote inline and adjacent-line Markdown images to standalone image paragraphs in native editor preview and article reading views so inserted attachment images render as images instead of falling back to `[filename]` text.

## [0.1.7] - 2026-12-01

### Fixed

- Automatically clean up stale loopback Kubo `api` and `gateway` files left behind after an ungraceful exit or job-object termination when no process is listening on the recorded port, preventing the IPFS node from getting stuck with a false foreign-API error on startup while continuing to reject active external or non-loopback API files.
- Polish native UI motion, keyboard accessibility, and visual alignment: replace continuous TTS marquee scrolling with a single eased pass that stays static under Reduced Motion; reveal Writing Desk card actions, cover artwork, trophy details, and badge controls on keyboard focus (`FocusVisible`); align Writing Desk card rows and article list selection slots; separate in-progress toast notifications from success toasts; raise light-mode muted text contrast; add smooth badge hover transitions and clickable Year in Review chapter navigation; unify primary button radii and humanize template setting labels.
- Redesign the Writing Achievements showcase into a frameless full-screen focal gallery with translucent Light/Dark backdrop, hover/focus-revealed previous/next arrows, keyboard arrow navigation, press-and-drag 3D medallion rotation with silhouette-matched thickness rim, dynamic sheen, back-face engraving, high-damping spring settle, and Reduced Motion fallback.

## [0.1.6] - 2026-11-30

### Added

- Amo pats the page in time with keyboard and mouse clicks, follows the pointer, and reacts to scrolling, quick pointer shakes, and gentle head strokes. It dozes off after inactivity and wakes with the next input.
- Added a miniature keyboard and mouse beneath Amo. Keycaps, mouse buttons, and the scroll wheel react to input, and the latest letter or digit appears briefly on the page.
- Added a right-click visibility menu for Amo that shares the desktop pet setting with the system tray.

### Fixed

- Made Amo track the pointer more smoothly while being dragged.

## [0.1.5] - 2026-11-30

### Fixed

- Ensure standalone NSIS upgrades as well as fresh installs create the `Kinpage.lnk` Desktop shortcut via `desktopshortcut.CreateInstalled` (supporting OneDrive-backed Desktop folders, managed icon cleanup on uninstall, and immediate Explorer refresh).

## [0.1.4] - 2026-11-29

### Fixed

- Create a Desktop shortcut (`Kinpage.lnk`) during standalone NSIS installation via `installer-guard` without overwriting existing shortcuts, matching the existing uninstaller cleanup.
- Bind the bundled `ipfs.exe` daemon to a Windows `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` job object and shut down the node before quitting from the taskbar tray so no orphaned `ipfs.exe` process remains after exiting Kinpage.

## [0.1.3] - 2026-11-29

### Added

- Added restrained motion polish across Native UI: sticky article title with a hairline reading progress bar in the reader top toolbar, a hover mini-achievement card on the Writing Desk 3D trophy, staggered entrance animation for the 4 Writing Achievements medal pedestals, a horizontal 5-tier 3D trophy shelf, a local scroll-storytelling Writing Year in Review sheet, subtle Writing Desk masthead parallax, empty-workspace intro unfold, a TTS speaking title marquee pill, and a downward mask-unfurl reveal for Writing Desk darkroom card covers.

## [0.1.2] - 2026-11-29

### Added

- Added quick toolbar actions on the article reader page to open the current article's remote (public gateway / custom domain) and local (Kubo gateway) URLs directly in the browser.
- Restored the Public IPFS Gateway selector (`eth.sucks`, `Aleph Cloud`, `dweb.link`, `ipfs.io`, persisted in `nativeui-layout.json` and searchable in Global Settings) and added copyable, browser-openable published site addresses (Public Gateway, Local Gateway, Cloudflare Pages, IPNS, and CID) in Publish Details, Site Settings → Publish Behavior, and the sidebar site context menu.
- Added a hover-only darkroom cover reveal for Writing Desk article and draft cards using eight embedded paper and bookbinding textures, keeping cards pure Letterpress paper at rest and gently developing a vertical-fade artwork veil on hover in both light and dark modes.

## [0.1.1] - 2026-11-29

### Added

- Wired the 3D metallic enamel writing medal and 5-tier trophy artwork (`bronze` to `orbit`) into the Writing Desk draggable badges, masthead trophy trigger, and Writing Achievements showcase using 256×256 scaled embedded assets while keeping the original high-resolution master PNGs untouched.

- Added Dawn, Tide, and Orbit app icons alongside the classic Kinpage icon. Choose an icon in General settings to update the window, notification area, and existing Kinpage desktop shortcut. General settings can also create the shortcut.
- Added Amo, an optional desktop pet that blinks, looks toward the pointer, and taps its page when clicked. Show or hide it in General settings or from the system tray. Drag it to move it, and Kinpage remembers where you left it.
- Added an apple tree to the Markdown editor. An apple lands on the page, reveals a local writing prompt, and lets the writer resume at the original cursor.
- Added eight original site templates with sample previews for magazines, portfolios, public notebooks, newsletters, changelogs, podcasts, travel journals, and link collections.
- Restored Day / Week / Month heatmap modes (`日` / `周` / `月`) on the Writing Desk masthead with a compact segmented switcher positioned directly below the Trophy icon and persisted in `nativeui-layout.json`.
- Added locally computed, freely draggable low-saturation writing badges (Active Days, Best Streak, Published Posts, and Live Planets) to the right of the Writing Desk date masthead alongside the 14-week activity heatmap, with persistent placement and collapse state in `nativeui-layout.json`, narrow-window trophy fallback, and a full Writing Achievements sheet (`macSheet`) with milestone progress and one-click layout reset.

### Changed

- Replaced the built-in site avatars with 12 original illustrations and centered the picker rows at wide and narrow window sizes.

### Changed

- Unified Global Settings and Site Settings window structure: added persistent current-site identity in Site Settings, moved Data Repository into Data & Storage and Publish Behavior (IPNS + Prewarm) into Publish & Pinning with per-page save isolation, upgraded both windows with field-level search, target highlighting, and "Back to Search Results", aligned Deployment targets to Cloudflare Pages and SSH (rsync) with persisted backend summaries and isolated modal drafts, separated Custom Code enable checkboxes from expand-to-edit controls, added per-action IPFS prerequisite notes, isolated AI Assistant and Local API modal drafts with distinct connection-test and save-vs-start feedback, and added in-page keyword filtering to App Logs.

### Fixed

- Preserve the Kinpage desktop shortcut when changing its icon on Windows installations that use short path aliases.
- Keep the window responsive while following, editing, or refreshing subscriptions. Show the article list as soon as it is saved and load the site icon in the background, with WebP support and a separate timeout per icon candidate.
- Allow slow article images to keep downloading while data arrives, and display registered relative images in the article reader and editor preview.
- Move the data repository on the next startup so recent saves, article and draft attachments, and local integration settings move together.
- Preserve registered cover images and regenerate recognized tag pages when exporting a previously imported `.planet` backup again.
- Save editor articles with a pending-publication status. Queue site publication in the background and keep newer content pending when an earlier revision finishes.
- Prompt to save or discard unsaved draft changes when quitting from the tray or closing a window without a tray.
- Refresh stale subscriptions at startup and every 15 minutes while running. Keep cached articles during outages and use the local calendar day for Today.
- Restore Check for Updates in General settings, with an optional startup check against a configured trusted source and verified installer downloads.
- Remove the installation's own desktop shortcut during NSIS uninstall while preserving shortcuts to other programs or with custom icons.

### Security

- Build bundled Kubo 0.43.2 from pinned upstream source with Go 1.27.4. Match the Kubo binary and its license materials across NSIS and MSIX, and link the vulnerability scan to both package hashes.
- Update the bundled Kubo build to gRPC 1.83.2, klauspost/compress 1.20.2, and OpenTelemetry 1.47.0 for four upstream advisory fixes.
- Query the IPFS Foundation's delegated read endpoint alongside the DHT for CID providers and signed IPNS records on the default mainnet profile. Keep provider announcements and IPNS publishing on the DHT.

## [0.1.0] - 2026-11-26

### Added

- Added Microsoft Store MSIX packaging configuration (`windows/msix/msix.config.json`, `windows/msix/AppxManifest.template.xml`), automated visual asset generation and `makeappx.exe` build script (`bun run build:msix` / `windows/scripts/build-msix.ps1` with `-Store` validation gates), Bun packaging tests, and setup documentation (`windows/docs/msix-packaging.md`).
- Added Windows taskbar window icon (`win.SetIcon`) and system tray icon (`mygo.NewTray`) with background running: closing the main window hides Planet to the taskbar tray so IPFS, Local API, and site maintenance keep running, left-clicking restores the window, and the localized tray menu provides Show and Quit actions.
- Restored full Native UI internationalization (`zh-CN`, `zh-TW`, `en`) across the sidebar, menus, toolbars, Writing Desk, reader, editor, subscriptions, site settings, integrations, and system tools, with an in-app live language switcher (`界面语言` / `Language`), persistent locale preference in `nativeui-layout.json`, and automatic fallback to `en` for missing languages or keys.

### Changed

- Renamed the application from **Planet Windows** to **Kinpage (邻页)** across the desktop app, tray and notifications, MyGo/NSIS/MSIX packaging metadata (`Kinpage.exe`, `dev.puremixlab.kinpage`, `kinpage-safe-setup-*.exe`), brand SVG wordmarks, and user documentation, while preserving `.planet` backup format and macOS Planet Local API compatibility.
- Redesigned Native UI settings with a ChatGPT-style progressive disclosure flow: a compact bottom-left `设置` (`Settings`) menu (`新建站点…`, `关注站点…`, `快捷发文`, `打开 IPFS 资源…`, and `更多设置…` / `Ctrl+,`), a unified grouped Global Settings window with sidebar search (`通用`, `数据与存储`, `网络与工具`, `智能与扩展`), and empty-state-first pages with secondary configuration modals across both Global Settings (AI, Local API, Published Folders, IPNS Keys) and Site Settings integrations (Deploy, Services, X, Telegram, Aggregation, Web3); moved the IPFS node status button to the sidebar bottom-right.

### Fixed

- Set `TitleBarHeight: 44` on the main Windows window so native minimize/maximize/close caption buttons vertically align with the 44px Native UI toolbar.

## [0.0.1-rc.1] - 2026-11-26

### Changed

- Unified the Native UI visual language across the Writing Desk, reader, editor, sidebar, preferences windows, and IPFS popover: fixed dark-mode secondary button and segmented control surfaces, aligned editor title/metadata/body edges, centered wide-screen reading and editing columns, switched selected article rows and sidebar/preferences icons to calm monochrome graphite accents, aligned primary CTAs to a single monochrome palette, improved dark-mode muted text contrast, and prevented short Writing Desk card rows from leaving trailing empty columns.

### Fixed

- Restored image rendering in the Native UI subscription reader for HTTP(S) images inside `<a href><img ...></a>` and `<picture><source>` elements, linked/inline Markdown images, Planet/IPFS/ENS relative image paths, unreferenced Planet attachments and RSS `<media:content>`/`<enclosure>` images, lazy-loaded HTML `data-src`/`srcset` attributes, WebP and SVG images, and hotlink-protected or HTTP/2-sensitive CDNs (using HTTP/1.1 transport, automatic `Referer` fallback on 403, and expiring error cache).

## [0.0.1-alpha.7] - 2026-11-26

### Added

- Added macOS Planet Local API, Web Client & Web3 parity features: `GET /v0/id`, `GET /v0/planets/my/:uuid/public/*` static site preview hosting, built-in `/app/` Web Client (with custom `Public/app` override support), Farcaster Mini App `.well-known/farcaster.json` configuration and generation, `dWebServices.xyz` hosted IPNS CID sync on publication, and an EIP-681 ETH creator tipping sheet (`打赏创作者 (ETH)…`).
- Added macOS Planet UX & navigation parity features: startup restoration of last selected site/article/subscription, persistent sidebar site and subscription ordering (`上移`/`下移`), in-app internal link navigation (`planet://`, relative article slugs, and followed ENS domains), empty-workspace "Follow Featured" onboarding action, and custom data repository relocation (`迁移数据仓库目录…` via `repo-location.json`).
- Added macOS Planet rich-media & reading parity features: automatic privacy-enhanced YouTube iframe embeds (`youtube.com/watch`, `youtu.be`, `youtube.com/shorts`) in Markdown rendering, interactive GFM To-Do checkboxes directly inside the native article reader, video attachment hardware-accelerated compression presets (`H.264`/`HEVC` 1080p & 720p via `ffmpeg`), automatic `_grid.jpg` / `_grid.png` derivative square thumbnails for gallery templates, and QuickPost media attachments with unsaved-content discard confirmation.
- Added macOS Planet IPFS & reliability parity features: `Ctrl+O` Open IPFS Resource via local gateway (supporting CID, IPNS, `ipfs://`, `ipns://`, and `.eth`/`.sol`/`.bit`/`.fc`), Quick Rebuild (index-only) vs Full Rebuild in site context menus, `https://webui.ipfs.io` CORS configuration for Kubo RPC, IPNS-publish-in-progress close confirmation guard, Windows system sleep prevention toggle (`SetThreadExecutionState`), and automatic external `library.json` change detection.
- Added macOS Planet content management parity features: custom article publish date editing in Article Settings, moving articles (with attachments and automatic slug deduplication) across sites, portable `.article.zip` single-article export and import (supporting macOS `.planetarticle` layouts with Zip Slip protection), multi-type article and subscription stars (`星标`/`待办`/`已完成`/`灵感`/`喜爱`/`计划`) with star-type list filtering, and non-destructive site archiving/unarchiving with a collapsible sidebar section.
- Added a writing activity overview to the dashboard: a GitHub-style contribution heatmap of daily writing actions (create/edit an article or draft) with day/week/cumulative granularity switches, an inline summary of the past year's actions and the current writing streak, and a daily trend chart for the last 7 or 30 days with separate article and draft series.

### Changed

- Pinned the Writing Desk (`写作台`) to the top of the sidebar above Smart Feeds (`阅读`) and redesigned the dashboard with an editorial Sequoia Letterpress aesthetic (`prefsCanvas` + elevated `prefsCard` with `0.5px` borders and top specular highlights): a unified seamless 44px toolbar with a single primary `写文章` action, a date masthead paired with a compact 14-week monochrome mini-heatmap, a single elevated manuscript draft sheet as the primary focal point, and a centered site-filterable 3:2 Letterpress article card grid with prose excerpts and word counts.
- Refactored the Native UI (`windows/internal/nativeui`) to match the macOS Planet three-column layout: streamlined the sidebar header (toggle, AI assistant, and `⋯` tools menu without brand text), unified Smart Feeds with solid color icons, swapped the sidebar bottom bar to IPFS status popover on the left and a `+` New/Follow menu on the right, replaced the permanent list search bar with a filter menu and `Ctrl+F` toggleable search, unified article/draft/subscription rows with relative dates and outlined badges, converted detail and dashboard toolbars to icon-only macOS actions, removed the duplicate reader header action row, added native right-click context menus, top-attached macOS sheets, keyboard shortcuts (`Ctrl+N`, `Ctrl+D`, `Ctrl+E`, `Ctrl+F`), and persisted resizable sidebar/list widths.
- Swapped the sidebar bottom bar order so the settings menu sits on the left and the IPFS node status button is pinned to the right edge, with the tools popup opening rightward within the sidebar.
- Streamlined the shared quality checks (`bun run check` / Windows CI) to run documentation checks, `gofmt`, `go vet`, tooling/release Bun tests, and uncached Go tests, removing legacy TypeScript/Vite frontend checks and builds.

### Removed

- Removed the legacy WebView frontend (`windows/src/`, `--legacy-webview` / `PLANET_LEGACY_WEBVIEW`), its 29 `happy-dom` UI tests, and unused frontend dependencies (`mygo-runtime`, `happy-dom`, `vite`, `typescript`); the app now launches exclusively in Native UI while retaining sandboxed WebView2 for template previews and subscription original webpage viewing.

## [0.0.1-alpha.6] - 2026-11-21

### Removed

- Removed the article grid/list view toggle and the grid rendering; the posts panel keeps the single-column article list for both my sites and subscriptions (the grid could not show a real multi-column layout at the panel width).

## [0.0.1-alpha.5] - 2026-11-21

### Added

- Aligned the article editor's tags and attachments with the macOS writer: dedicated toolbar entries for photos (multi-select), video, and audio with the one-video/one-audio-per-article replacement rule, inline video and audio players above the editor, a media tray with image thumbnails and drop support, right-click cover management (Set/Unset as Hero Image) with manual covers surviving saves and draft publication, attachment removal that also strips the matching Markdown references, media pasted or dropped onto the editor inserted at the cursor, current tags shown inline in the editor controls with an inline add field, a "Previously Used Tags" list with per-label counts in the tags popover, and attachment entry points that lazily create the local draft so brand-new articles accept attachments immediately.
- Added standalone tool panels: IPNS Key Manager (list/import/export `.key`), categorized live App Log Viewer (`IPFS`, `SSH Rsync`, `Cloudflare Pages`, `Planet`), Downloads Manager, and Template Directory Live Reload Monitor (`CheckTemplateModified`), plus Web3 extensions (`.bit` / `.sol` / `.fc` domain resolution & Kubo DoH resolvers, ETH donation address, Juicebox project badge, article `nft.json` metadata generation) and multi-language UI switching (`zh-CN`, `zh-TW`, `en`).
- Added Published Folders (`发布文件夹`) to publish arbitrary local directories directly to IPFS/IPNS with CID version history, per-site Content Aggregation (`跨源内容聚合`) from RSS/Atom/JSON/IPNS/ENS feeds, and a Quick Post (`快速发帖`) modal with optional image attachment upload.
- Added the built-in local RESTful HTTP API server (`127.0.0.1`, `/v0/ping`, `/v0/planets/my`, `/v0/planets/my/:id/articles`, `/v0/planets/my/:id/publish`, `/v0/search`) with optional HTTP Basic Auth and a real-time request log console in the UI, plus the `pn` CLI tool (`windows/cmd/pn`) supporting `--source auto|api|disk` and `--json`.
- Added BM25 + semantic vector Reciprocal Rank Fusion (`HybridSearch`) with CJK bigram tokenization, a "Related Articles" (`相关文章`) finder in the reader, a Local AI Assistant & Settings dialog (`Ollama` / `LM Studio` / OpenAI-compatible endpoints with encrypted API token storage and article/library context), an Article TTS Speech Player (`ArticleSpeechPlayer`) with pause/resume and playback speed controls, and full site/article settings editing for imported sites.
- Added article `heroImage` derivation from Markdown and image attachments, an article list / grid view toggle, clipboard image paste and drag-and-drop image attachments with Markdown list auto-continuation in the editor, and a built-in retro/pixel Avatar Gallery (`Nostalgia`, `Monochrom`, `Pixel Planet`, `Pixel Nomad`) with the `saveRoundAvatar` circular crop option.
- Added article pinning (`pinned`), site custom HTML code injection (`customCodeHead`, `customCodeBodyStart`, `customCodeBodyEnd`), and per-site `publishAsIPNS` / `prewarmNewPost` publishing preferences across Site Settings, Article Settings, static/template site generation, public gateway prewarming, and `.planet` backup export.
- Pushed the locally signed IPNS routing record (`Type 5` from Kubo `/api/v0/routing/get`, up to 2048 bytes) directly to `POST <pinnable>/record` after verified Pinnable pin requests so Pinnable can immediately re-announce the record to the DHT while the local node is offline.
- Added subscription settings (edit display name, change feed/Planet URL, and delete subscription directly from the subscription header or dialog) alongside the existing workspace menu actions.

### Changed

- Redesigned the Site Settings modal into a wide two-column multi-page desktop preferences layout where each left sidebar menu item (`基本资料`, `域名与社交资料`, `选择模板`, `模板设置`, `播客设置`, `SSH / Cloudflare 发布`, `固定服务`, `Filebase / 统计`, `Telegram 同步`, `X 同步`) opens its own dedicated configuration page directly in the right pane without second-level popup dialogs, while keeping the Create Site modal compact.
- Displayed each subscribed site's own icon or website favicon (from Planet `avatar.png` / `favicon.ico`, feed icons, HTML icon links, or `avatar.png` / `favicon.ico` fallbacks) in the sidebar and reading views, using a neutral website icon fallback instead of first-letter initials when no site icon is available.
- Switched online IPNS publication (`name/publish`) from spawning `ipfs.exe` CLI subprocesses to Kubo's direct loopback HTTP RPC (`/api/v0/name/publish`) with proxy bypass, structured JSON/error parsing, context cancellation, and non-blocking execution relative to the command mutex.
- Displayed each subscribed site's own icon or website favicon (from Planet `avatar.png` / `favicon.ico`, feed icons, HTML icon links, or `/favicon.ico`) in the sidebar and reading views, using a neutral website icon fallback instead of first-letter initials when no site icon is available.
- Refined the macOS-style Windows UI/UX across all three panes and dialogs: continuous 52px top bar hairline across posts and workspace, left-gutter unread indicators so article titles align vertically, symmetric article selection cards, 6px overlay-style scrollbars without arrow buttons, aligned editor rail (title, metadata pill, body, footer), macOS Inset Grouped settings lists inside Site Settings with a fixed header divider, and a compact, HIG-ordered IPFS node status dialog.
- Changed the default public IPFS gateway from `ipfs.io` (now rate-limited/sunsetting) to `eth.sucks`, labeled rate-limited gateways in Settings and the publication dialog, and surfaced public reachability and `/p2p-circuit` relay count in the IPFS node status dialog.

### Fixed

- Restored the shared dialog header/body/footer chrome for the AI assistant, local API console, and Quick Post settings dialogs so their titles, content padding, and action bars match the other settings dialogs, and made the App Log category and Quick Post site selectors span the dialog width like sibling form controls.
- Allowed IPFS node status and repository size queries to read Kubo's concurrent loopback RPC without failing with "节点正忙，请稍后刷新" during background IPNS renewal, site publication, or subscription refresh.
- Triggered recursive `routing/provide` announcements after site publication, startup, and IPNS renewal, automatically re-announcing published CIDs once Kubo acquires public or `/p2p-circuit` relay reachability after cold start.

## [0.0.1-alpha.4] - 2026-11-19

### Changed

- Upgraded the MyGo Go module, `mygo-runtime`, and `mygo-cli` together from `0.7.4` to `0.10.0`, regenerated the TypeScript bridge bindings, and re-audited the upstream NSIS template and standalone safe installer build.
- Updated `github.com/ethereum/go-ethereum` to `1.17.10`, `go.opentelemetry.io/otel/trace` to `1.47.0`, and `vite` to `8.3.8`.

## [0.0.1-alpha.3] - 2026-11-19

### Changed

- Modernized the light interface in place while keeping the graphite direction and layout: legacy blue-gray and Fluent-blue literals now read the shared semantic tokens, font sizes and radii follow unified scales with an 11px text floor, spacing rhythm and heading weights are consistent, and sidebar/overview transitions use shared duration and easing tokens. Functional colors (traffic chart, site icon tints, import warning) are unchanged.
- Styled the Windows workspace after the original macOS Planet interface (cool neutral sidebar, circular site avatars, colour-coded Smart Feeds icons with pill unread counts, macOS blue article selection, unified 52px toolbars, system light/dark adaptation, formatted subscription dates and refined reading typography).
- Applied Kubo's desktop low-power defaults (`autoclient` routing, bounded `Swarm.ConnMgr` limits, disabled AutoNAT/relay server roles) during repository initialization while preserving explicit overrides, and switched periodic IPFS status and repository-size reads to direct loopback RPC calls to avoid repeated `ipfs.exe` child-process launches on Windows.

### Fixed

- Upgraded the Go toolchain requirement to `1.27.4` to address `GO-2026-6859` in `net/http`.
- Improved the contrast of input, select, secondary-button and radio/checkbox-card boundaries on the Windows light surfaces.
- Improved editor placeholders, selected-row details, sidebar errors, IPFS chart labels, removed-site IDs and template-library text contrast.
- Unified error and destructive-action colors, added non-color selection indicators to navigation, article rows, the first draft and editor view controls, and aligned template selection with the graphite palette.
- Kept the last loaded dashboard visible when a background refresh fails, with an error message and an available refresh action to retry.
- Restored the saved public gateway in the visible radio group at startup so its selected option matches the links in use.
- Aligned the compact dashboard's visual and keyboard order: at widths up to 1100px, drafts and recent articles now precede site status and analytics; the site-status heading and create-site action remain visible.
- Marked rejected form fields with a danger-colored boundary in site, article and X sync settings, including converted radio-card choices, so the field behind an error message is visible without relying on focus alone.

## [0.0.1-alpha.2] - 2026-11-06

### Changed

- Unified the Windows application, installer and uninstaller icons, sidebar brand mark and web-preview favicon around the Neighbor Pages identity, with maintained SVG logo sources and a branding guide.
- Reorganized the README around downloading and getting started, with clearer Windows prerequisites and known limitations.

### Known limitations

- This remains an experimental, unsigned Windows x64 prerelease. SHA-256 checks confirm file integrity, not publisher identity. The final installer must pass the disposable Windows Server 2025 native smoke workflow before publication; the release includes its package-specific evidence.
- Windows 10/11 GUI, WebView2 failure handling, Chinese input, DPI transitions, real cross-version upgrades, interrupted upgrades and power-loss recovery remain unverified. Real Mac backup compatibility and live external-service integrations are also unverified. Use an isolated Windows user profile with disposable data and keep original backups; see the [acceptance scope](https://github.com/Stdq123/planet-windows/blob/v0.0.1-alpha.2/docs/acceptance-0.0.1-alpha.2.md).
- No production update feed is configured. Download manually; existing alpha.1 installations are not claimed to have passed cross-version upgrade acceptance. Earlier `0.2.0`/`0.3.0` development installations cannot downgrade to this version.

## [0.0.1-alpha.1] - 2026-11-06

### Known limitations

- This is an experimental, unsigned Windows x64 prerelease. The application and installer have no Authenticode publisher signature; SHA-256 checks confirm file integrity only.
- Native silent installation, same-package reinstallation, refusal of locked or modified files, and uninstall with data preservation have passed on Windows Server 2025. Full Windows 10/11 GUI, WebView2 failure handling, Chinese input, interrupted upgrades and power-loss recovery remain unverified. These are explicitly accepted alpha limitations, not passed checks; see the [acceptance scope](https://github.com/Stdq123/planet-windows/blob/main/docs/acceptance-0.0.1-alpha.1.md).
- Use a fresh Windows user profile for alpha testing. Earlier `0.2.0`/`0.3.0` development installations cannot downgrade to this version. Real Mac backup round trips and live external-service integrations remain unverified; keep original backups.
- No production update feed is preconfigured. Download this alpha manually from GitHub Releases. Corresponding source, rebuild instructions, SHA-256 checksums and the final package audit accompany the release.

### Security

- Updated Markdown rendering to reject encoded and automatic script URLs ([GO-2026-5320](https://pkg.go.dev/vuln/GO-2026-5320)), with a regression test covering links and images.
- Updated the HTML parser and renderer to fix reachable issues in untrusted feed and preview content ([GO-2026-6860](https://pkg.go.dev/vuln/GO-2026-6860), [GO-2026-6866](https://pkg.go.dev/vuln/GO-2026-6866)).

### Added

- Corresponding source archives containing pinned Go dependencies and go-ethereum source, with release-time commit and checksum validation and library rebuilding instructions.
- A manually triggered installer smoke workflow that uses a disposable native Windows VM and retains the tested package with installation, refusal and uninstall evidence.
- Optional X (Twitter) article sync after successful IPNS publication, with encrypted local credentials, manual history sync, persistent delivery status and explicit recovery for uncertain requests.
- Per-site Telegram group or channel synchronization after successful publication, with title, summary and article link, encrypted local bot credentials, duplicate suppression, message updates and manual retry.
- An all-sites startup overview with local content totals, recent drafts and articles, publication states, and on-demand IPFS and Plausible access.
- A single `bun run check` command for Go formatting and static analysis, frontend and Go tests, TypeScript checks and the frontend production build.
- Optional Git hooks to catch staged whitespace errors before commits and run the shared checks before pushes.
- A Chinese Git workflow guide covering branches, focused commits, pull requests, versioning and mirror synchronization.
- Weekly dependency update proposals for GitHub Actions, Go modules and Bun packages, with up to three open version-update PRs per ecosystem, plus security-update PRs for supported dependencies. Updates require local verification, passing CI and manual merging.
- Local release preparation with version/Changelog checks, explicit draft notes, installer SHA-256, audit results and a source-checkout record.
- Local Bun and Go vulnerability checks, plus documented native Windows release acceptance and recovery requirements.
- Main-branch and release-tag protection rules, maintainer routing and private security-report guidance.

### Changed

- Retain all five bundled templates and their pinned upstream sources, attribution and available license texts, and remove the project's template pending-review release gate. This does not assign new licenses to upstream assets.
- Complete four missing Kubo notice entries using pinned source and nested-license evidence, with exact module and file checks that reject changed or unsupported inputs.
- Set the first public prerelease to `0.0.1-alpha.1`, resetting the untagged development numbering. Release preparation, update manifests and the installer support SemVer prereleases with numeric identifier ordering. Stable installations skip prerelease updates; prerelease installations can update to later prereleases or stable versions. Existing `0.2.0`/`0.3.0` development installations reject this version as a downgrade; use an isolated, fresh Windows user profile for alpha testing.
- Allow explicitly selected unsigned prereleases through `release:prepare -Release -AllowUnsignedPrerelease`, with actual signing status, SHA-256 checksums and an unsigned distribution notice. Stable releases still require valid Authenticode signatures; invalid signatures remain blocked. Checksums do not authenticate publisher identity, and the exception does not waive license review or native Windows acceptance.
- Documentation-only pushes and pull requests now run lightweight encoding, Markdown and local-link checks without application tests or a frontend build; code, mixed changes and manual CI runs retain the full quality checks.
- Renamed the Chinese overview navigation, heading, refresh label and loading/error messages to “写作台”.
- Rebuilt the all-sites overview from the approved Figma writing workspace, with the subsequent neutral-palette revision: warm white surfaces, graphite controls, compact draft/article rows, inline totals and an adaptive site-status rail. Writing selects the destination site when needed; recent articles can be filtered by site and longer recent lists expanded.
- Refined the writing workspace with a narrower navigation/list rail, aligned title and body, compact view controls, and an on-demand tag/attachment panel that does not move the text. Publication details remain available in the workspace menu.

- Updated RSS, Atom and JSON Feed parsing to gofeed 1.5.0, preserving feeds with long preambles and rejecting invalid null JSON items without crashing.
- Updated the MyGo desktop framework, frontend runtime and build CLI together to 0.7.4, with the installer safety hook re-audited for that version.
- Windows CI uses shared quality and dependency security checks with pinned action revisions, and runs automatically on pull requests and pushes to main.
- Repository defaults now specify UTF-8 and consistent line endings, and exclude local credentials, Planet backup directories and build output from new commits.

### Fixed

- Keep installer auditing compatible with 7-Zip versions that expose NSIS-generated uninstallers, checking both copies for matching content while continuing to reject unknown or duplicate payload entries.
- Isolate release-test Git subprocesses from push-hook environment variables so checks in linked worktrees cannot modify the source repository's refs or configuration.
- Preserve a manually expanded article list while resizing the editor, and close article details with Escape without interfering with Chinese input composition or discarding pending tags.
- Aligned dashboard navigation and page headings, statistic labels and values, article columns, and site/service card content across desktop window sizes.
- Platinum template verification accepts LF and CRLF stylesheets while still rejecting changed content, so clean Git checkouts can use the bundled template.
- Service configuration accepts Windows short directory names while continuing to reject symbolic links and junctions in configuration paths.
