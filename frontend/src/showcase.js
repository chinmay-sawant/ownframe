export const showcaseIntro = 'Pick an example to see its screenshots, live demo, and source.';

const leadingShowcaseIds = ['wispr-flow', 'code-view', 'spotify-player', 'teams', 'telegram', 'trade', 'jmap-mail', 'desktop-overlays', 'eyes'];

export const showcaseSections = [
  {
    id: 'code-view',
    title: 'Code Review',
    layout: 'single',
    before: '`own-code` is the flagship desktop application of ownframe. It is a native multi-pane code viewer with syntax highlighting in pure Go, a visual git commit graph, and word-level diff pairing with 26 ns idle ticks and zero webview overhead.',
    after: '[Source code](https://github.com/chinmay-sawant/own-code)',
    media: [
      { src: 'assets/screenshots/demos/code-view.webp', animated: 'demos/code-view.webp', autoplayPreview: true, alt: 'Animated preview of the Code Review app with the appearance settings and Liquid Glass themes open', caption: 'Code Review', width: 1280, height: 688, nativeDisplay: true },
      { src: 'assets/screenshots/demos/vskode-demo.webp', alt: 'Code Review dark editor showing Markdown documentation with the file explorer and commit status bar', caption: 'Editing Markdown', width: 800, height: 428, nativeDisplay: true },
    ],
  },
  {
    id: 'telegram',
    title: 'Telegram',
    layout: 'grid-4',
    before: '`ownframe-examples/telegram` is the phone-first example. These Pixel 7 screens use the same HTML template that `go run ./telegram` opens on desktop, bound to Android with `ebitenmobile`. `sh ownframe-examples/scripts/android.sh install` binds it, builds a debug APK with Gradle, and installs it over `adb`. See the [Android setup guide](https://github.com/chinmay-sawant/ownframe-examples/tree/master/telegram/android/README.md).',
    after: '[Try the live WebAssembly demo](frontend/public/demos/telegram/index.html) (51 MB download)\n\nTaps, tabs, opening a chat, drag-to-scroll, and the soft keyboard work on the phone. The system Back gesture returns from a chat. The top bar and composer stay pinned above the scrolling messages. The arm64 debug APK is 29 MB; binding all four ABIs puts one APK at 188 MB.\n\n[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/telegram)\u00a0·\u00a0Build the arm64 release APK with `ownframe-examples/scripts/android-release.sh telegram`.',
    media: [
      { src: 'assets/screenshots/android/telegram/telegram-chats.webp', alt: 'Chat list with search, unread badges, pinned and muted chats', caption: 'Chats', width: 540, height: 1095 },
      { src: 'assets/screenshots/android/telegram/telegram-thread.webp', alt: 'Conversation with bubbles, timestamps, read ticks, and a composer', caption: 'Conversation', width: 540, height: 1095 },
      { src: 'assets/screenshots/android/telegram/telegram-contacts.webp', alt: 'Contacts tab with last-seen times', caption: 'Contacts', width: 540, height: 1095 },
      { src: 'assets/screenshots/android/telegram/telegram-settings.webp', alt: 'Settings tab with a dark mode toggle', caption: 'Settings', width: 540, height: 1095 },
      { src: 'assets/screenshots/android/telegram/telegram-settings-dark.webp', alt: 'Settings in the dark theme', caption: 'Settings, dark', width: 540, height: 1095 },
      { src: 'assets/screenshots/android/telegram/telegram-chats-dark.webp', alt: 'Chat list in the dark theme', caption: 'Chats, dark', width: 540, height: 1095 },
      { src: 'assets/screenshots/android/telegram/telegram-thread-dark.webp', alt: 'Conversation in the dark theme', caption: 'Conversation, dark', width: 540, height: 1095 },
    ],
  },
  {
    id: 'teams',
    title: 'Teams',
    layout: 'single',
    before: 'Teams is a native chat and collaboration app built with Go, HTML, and CSS. [Watch the Teams demo](https://x.com/chinmay_sawant_/status/2107548496194895993/video/1).',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/teams)\u00a0·\u00a0[Watch the local demo recording](assets/screenshots/demos/teams.webp)',
    media: [
      { src: 'assets/screenshots/demos/teams.webp', animated: 'demos/teams.webp', alt: 'Animated preview of the Teams chat and collaboration app', caption: 'Teams', width: 720, height: 402, nativeDisplay: true },
    ],
  },
  {
    id: 'spotify-player',
    title: 'Spotify Player',
    layout: 'single',
    before: 'The Spotify Player is a Go desktop app. ownframe renders its HTML and CSS with Blinkless, and Ebitengine handles the native window and bundled audio. It uses no WebView. Phone apps use ownframe\'s Ebitengine Mobile binding; this example does not have a mobile wrapper. Its `-web` mode serves a picture of the page over HTTP.',
    after: '[Try the live WebAssembly demo](frontend/public/demos/spotify-player/index.html) (compressed download, includes bundled audio)\n\n[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/spotify-player)',
    media: [
      { src: 'frontend/public/demos/videos/spotify.webp', alt: 'Animated Spotify Player demo showing Home, Search, Library, Liked Songs, Browse, Radio, Queue, Profile, and playlist screens', caption: 'Spotify Player', width: 780, height: 520, nativeDisplay: true },
    ],
  },
  {
    id: 'pet-care',
    title: 'Pet Care',
    layout: 'grid-3',
    before: 'Pet Care is a cross-platform example. The Android captures are from a Pixel 7, and the desktop capture shows the same app in its native Windows window.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/pet-care)',
    media: [
      { src: 'assets/screenshots/android/pet-care/pet-care-login.webp', alt: 'Pet Care login screen in the light theme', caption: 'Login, light', width: 1080, height: 2400 },
      { src: 'assets/screenshots/android/pet-care/pet-care-home.webp', alt: 'Pet Care home screen after sign-in', caption: 'Today', width: 1080, height: 2400 },
      { src: 'assets/screenshots/android/pet-care/pet-care-settings-dark.webp', alt: 'Pet Care settings screen in the dark theme', caption: 'Settings, dark', width: 1080, height: 2400 },
      { src: 'assets/screenshots/windows/pet-care/pet-care.webp', alt: 'Pet Care desktop application showing the Today screen', caption: 'Pet Care Windows', width: 1882, height: 982, wide: true },
    ],
  },
  {
    id: 'digital-wellbeing',
    title: 'Digital Wellbeing',
    layout: 'grid-3',
    before: 'Mochi is a Pixel 7 Android example that turns Android Digital Wellbeing usage stats into a gentle dashboard. Browse a week, tap a day for its breakdown, see weekly insights and weekday/weekend totals, or choose an app to focus the chart. Usage data comes from Android\'s Usage Access permission and stays on the phone.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/digital-wellbeing)\u00a0·\u00a0Build the APK with `ownframe-examples/digital-wellbeing/android/build.sh`.',
    media: [
      { src: 'assets/screenshots/digital-wellbeing/dashboard.webp', alt: 'Mochi dashboard with a seven-day usage chart and daily summary', caption: 'Dashboard', width: 1080, height: 2400 },
      { src: 'assets/screenshots/digital-wellbeing/day-detail.webp', alt: 'Mochi dashboard focused on a selected day', caption: 'Selected day', width: 1080, height: 2400 },
      { src: 'assets/screenshots/digital-wellbeing/weekly-insights.webp', alt: 'Weekly Insights with most-used apps and daily average', caption: 'Weekly Insights', width: 1080, height: 2400 },
      { src: 'assets/screenshots/digital-wellbeing/all-apps.webp', alt: 'All Apps list with application icons and usage totals', caption: 'All apps', width: 1080, height: 2400 },
      { src: 'assets/screenshots/digital-wellbeing/choose-app.webp', alt: 'Choose an app list sorted by usage time', caption: 'Choose an app', width: 1080, height: 2400 },
    ],
  },
  {
    id: 'desktop-overlays',
    title: 'Desktop overlays',
    layout: 'single',
    before: 'The desktop cat stays above other windows and lets clicks pass through its transparent pixels.',
    after: '[Watch the demo](https://x.com/chinmay_sawant_/status/2106829998409789929)\n\n[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/desktop-cat)',
    media: [
      { src: 'assets/screenshots/demos/desktop-cat.webp', animated: 'demos/desktop-cat.webp', alt: 'Desktop cat overlay preview', caption: 'Desktop cat overlay', width: 880, height: 476, nativeDisplay: true },
    ],
  },
  {
    id: 'wispr-flow',
    title: 'Wispr Flow',
    layout: 'single',
    before: 'The Wispr Flow example is an HTML and CSS interface rendered by ownframe.',
    after: '[Try the live WebAssembly demo](frontend/public/demos/wispr-flow/index.html) (52 MB download)\n\n[Watch the demo](https://x.com/chinmay_sawant_/status/2106788230154871126)\n\n[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/wispr-flow-dashboard)',
    media: [
      { src: 'assets/screenshots/demos/wispr-flow.webp', animated: 'demos/wispr-flow.webp', autoplayPreview: true, alt: 'Animated Wispr Flow dashboard showing Dictation, Notetaker, Insights, Dictionary, Snippets, Style, Transforms, Scratchpad, Invite, Free Month, Settings, Help, and Voice Profile screens', caption: 'Wispr Flow', width: 1906, height: 1165 },
    ],
  },
  {
    id: 'dino-run',
    title: 'Dino Run',
    layout: 'single',
    before: 'An endless runner built with HTML, CSS, and Go.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/dino)\u00a0·\u00a0Build the arm64 release APK with `ownframe-examples/scripts/android-release.sh dino`.',
    media: [
      { src: 'assets/screenshots/demos/dino.webp', alt: 'Dino Run example preview', caption: 'Dino Run', width: 1888, height: 1074 },
    ],
  },
  {
    id: 'eyes',
    title: 'Eyes',
    layout: 'grid-4',
    before: '`ownframe-examples/eyes` is a cute robot-eyes demo: two big boxy rounded eyes on black that blink, look around, breathe, and cycle moods. The same page runs on desktop with `go run ./eyes` and on Android through `ebitenmobile`. `sh ownframe-examples/scripts/android-eyes.sh install` binds it, builds a debug APK with Gradle, and installs it over `adb`.',
    after: 'Taps change the mood, swipes look around, keys 1-5 pick a mood, and the phone build auto-cycles a mood every 8 seconds with random glances and blinks.\n\n[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/eyes)\n\n[Download arm64 APK](https://github.com/chinmay-sawant/ownframe/releases/download/android-reference-2026-11-20/eyes-arm64-release.apk)',
    media: [
      { src: 'assets/screenshots/android/eyes/eyes-idle.webp', alt: 'Idle robot eyes on a black phone screen', caption: 'Idle', width: 2400, height: 1080 },
      { src: 'assets/screenshots/android/eyes/eyes-curious.webp', alt: 'Curious robot eyes with one eye stretched tall', caption: 'Curious', width: 2400, height: 1080 },
      { src: 'assets/screenshots/android/eyes/eyes-sleepy.webp', alt: 'Sleepy robot eyes half closed into cups', caption: 'Sleepy', width: 2400, height: 1080 },
      { src: 'assets/screenshots/android/eyes/eyes-surprised.webp', alt: 'Surprised robot eyes wide open', caption: 'Surprised', width: 2400, height: 1080 },
      { src: 'assets/screenshots/android/eyes/eyes2-60fps.webp', alt: 'Second animated eyes demo blinking and cycling moods', caption: 'Animated demo 2', width: 1066, height: 480, wide: true },
      { src: 'assets/screenshots/android/eyes/eyes-60fps.webp', alt: 'First animated eyes demo blinking and cycling moods', caption: 'Animated demo 1', width: 1066, height: 480, wide: true },
    ],
  },
  {
    id: 'login',
    title: 'Login',
    layout: 'single',
    before: '`ownframe-examples/login` is the sign-in starter and the first maintained teaching example: real inputs, clipboard, and an app-level undo stack. `go run ./login` opens it on desktop. Both fields accept `secret`.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/login)',
    media: [
      { src: 'assets/screenshots/demos/login.png', alt: 'Login sign-in screen with email and password fields', caption: 'Login', width: 480, height: 640, nativeDisplay: true },
    ],
  },
  {
    id: 'trade',
    title: 'Trade',
    layout: 'single',
    before: '`ownframe-examples/trade` is the Meridian dark trading terminal: watchlist, candlestick chart, quote rail, order blotter, and more screens over a seeded synthetic market. All motion is CSS; devtools open by default. `go run ./trade` opens it on desktop.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/trade)',
    media: [
      { src: 'assets/screenshots/demos/trade.png', animated: 'demos/trade.webp', autoplayPreview: true, alt: 'Meridian trading terminal with watchlist, candlestick chart, and order blotter', caption: 'Trade', width: 1600, height: 900, nativeDisplay: true },
    ],
  },
  {
    id: 'loglens',
    title: 'Loglens',
    layout: 'single',
    before: '`ownframe-examples/builder/loglens` is the observability dashboard exercising the component set: overview, logs, traces, and incident room. `go run ./builder/loglens` opens it on desktop.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/builder/loglens)',
    media: [
      { src: 'assets/screenshots/demos/loglens.png', alt: 'Loglens observability dashboard overview with events and service health', caption: 'Loglens', width: 1440, height: 960, nativeDisplay: true },
    ],
  },
  {
    id: 'inventory',
    title: 'Inventory',
    layout: 'single',
    before: '`ownframe-examples/builder/inventory` is a light-theme inventory-health dashboard (Northwind Goods) built with the Go builder (`ui` + `components/chadcn`): KPI strip, stock-health table, bin-utilization heat grid, inbound purchase orders, and value by category. `go run ./builder/inventory` opens it on desktop.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/builder/inventory)\n\n[Reference image](https://x.com/glideapps/status/2118001243641835997)',
    media: [
      { src: 'assets/screenshots/demos/inventory.png', alt: 'Northwind Goods inventory health dashboard with KPIs, stock table, and bin utilization heat grid', caption: 'Inventory', width: 1440, height: 960, nativeDisplay: true },
    ],
  },
  {
    id: 'jmap-mail',
    title: 'JMAP Mail',
    layout: 'single',
    before: '`ownframe-examples/builder/jmap-mail` is a three-pane desktop mail client mockup (Postmark) built with the public Go `ui` API. `go run ./builder/jmap-mail` opens it on desktop.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/builder/jmap-mail)',
    media: [
      { src: 'assets/screenshots/demos/jmap-mail.webp', animated: 'demos/jmap-mail.webp', autoplayPreview: true, alt: 'Animated preview of the Postmark three-pane mail client with mailboxes, inbox list, and message view', caption: 'JMAP Mail', width: 1280, height: 688, nativeDisplay: true },
    ],
  },
  {
    id: 'mailpulse',
    title: 'MailPulse',
    layout: 'single',
    before: '`ownframe-examples/builder/mailpulse` is an email engagement dashboard built with the `ui` builder and `components/chadcn`: KPI tiles with delta pills, an open-rate heatmap, and an engagement funnel. `go run ./builder/mailpulse` opens it on desktop.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/builder/mailpulse)\n\n[Reference image](https://x.com/jubayer6910/status/2116970231793058125)',
    media: [
      { src: 'assets/screenshots/demos/mailpulse.png', alt: 'MailPulse engagement dashboard with open and click rates, send-time heatmap, and funnel', caption: 'MailPulse', width: 1440, height: 960, nativeDisplay: true },
    ],
  },
  {
    id: 'excel',
    title: 'Excel',
    layout: 'grid-3',
    before: '`ownframe-examples/builder/excel` is a spreadsheet in the style of Excel, built with the Go builder (`ui` + `components/chadcn`). The starter workbook is Quarterly_Model.xlsx: a regional sales table, an empty sheet, a summary, twelve quarters, and charts bound to those tables. `go run ./builder/excel` opens it on desktop.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/builder/excel)',
    media: [
      { src: 'assets/screenshots/demos/excel/sheet1.webp', alt: 'Excel Sheet1 regional sales table with quarter totals and growth', caption: 'Sheet1', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/excel/sheet2.webp', alt: 'Excel Sheet2, an empty grid in the starter workbook', caption: 'Sheet2', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/excel/summary.webp', alt: 'Excel Summary sheet with revenue totals and a quarter revenue table', caption: 'Summary', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/excel/quarterly.webp', alt: 'Excel Quarterly sheet with twelve quarters of revenue, profit, and margin', caption: 'Quarterly', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/excel/charts.webp', alt: 'Excel Charts sheet with region, product, and quarter charts bound to the sample tables', caption: 'Charts', width: 1440, height: 960, nativeDisplay: true },
    ],
  },
  {
    id: 'quarry',
    title: 'Quarry',
    layout: 'grid-3',
    before: '`ownframe-examples/builder/quarry` is a local-first SQLite and PostgreSQL client built with the Go `ui` builder and `components/chadcn`. It opens with a seeded SQLite database for browsing tables, running SQL, inspecting plans, and monitoring database activity.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/builder/quarry)',
    media: [
      { src: 'assets/screenshots/demos/quarry/query-results.webp', alt: 'Quarry SQL editor with a joined order query and its result rows', caption: 'Query results', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/quarry/orders.webp', alt: 'Orders table with status, total, and placed-at columns', caption: 'Orders', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/quarry/monitor.webp', alt: 'Quarry live database monitor with throughput, connection, size, and latency charts', caption: 'Monitor', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/quarry/connections.webp', alt: 'Quarry connection manager with SQLite and PostgreSQL connection options', caption: 'Connections', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/quarry/history.webp', alt: 'Quarry query history with saved statements and execution details', caption: 'History', width: 1440, height: 960, nativeDisplay: true },
      { src: 'assets/screenshots/demos/quarry/settings.webp', alt: 'Quarry settings for theme, row limit, monitoring, and safety options', caption: 'Settings', width: 1440, height: 960, nativeDisplay: true },
    ],
  },
  {
    id: 'depth-alert',
    title: 'Depth Alert',
    layout: 'portrait',
    before: 'Depth Alert is an experimental Android app that reads ARCore depth from the center of the camera view and maps it to haptic signals. WALK requires twelve consecutive clear observations. A nearby surface reports STOP, and a surface within 1.2 m reports STOP NOW. It is a prototype, not a mobility aid.',
    after: '[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/depth-alert)\n\n[Download signed arm64 APK](https://github.com/chinmay-sawant/ownframe/releases/download/android-reference-2026-11-20/depth-alert-arm64-release.apk)\u00a0·\u00a0[Build and safety notes](https://github.com/chinmay-sawant/ownframe-examples/tree/master/depth-alert/README.md)',
    media: [
      { src: 'assets/screenshots/android/depth-alert/depth-alert-pixel7.webp', alt: 'Depth Alert running on a Pixel 7 with its live camera preview, current signal, distance, and depth coverage', caption: 'Depth Alert on Pixel 7', width: 1080, height: 2400 },
    ],
  },
  {
    id: 'ui-builder',
    title: 'UI builder',
    layout: 'single',
    before: '`ownframe-examples/builder/ui-builder` is the component gallery. It is built with package `ui` and `components/chadcn`. The host owns open and selected state. The set has 110 constructors. Desktop command: `go run ./builder/ui-builder`.',
    media: [
      { src: 'assets/screenshots/demos/ui-builder.png', alt: 'UI builder gallery of chadcn components in a desktop window', caption: 'UI builder', width: 1120, height: 760, nativeDisplay: true },
    ],
    after: '[Try the live WebAssembly preview](frontend/public/demos/ui-builder/index.html). This preview is not a 1.0 host. Desktop `Run` and Android `BindMobile` are the 1.0 hosts.\n\n[Source code](https://github.com/chinmay-sawant/ownframe-examples/tree/master/builder/ui-builder)\n\nSupported components are listed on the [components page](documentation/components.md).',
  },
].sort((left, right) => {
  const leftOrder = leadingShowcaseIds.indexOf(left.id);
  const rightOrder = leadingShowcaseIds.indexOf(right.id);
  if (leftOrder === -1) return rightOrder === -1 ? 0 : 1;
  if (rightOrder === -1) return -1;
  return leftOrder - rightOrder;
});
