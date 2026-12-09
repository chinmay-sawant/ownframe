import React from 'react';

const steps = [
  {
    n: '01',
    title: 'Describe',
    body: <>Write HTML and CSS templates, compile them to Go with <code>ownframegen</code>, or build elements in Go with <code>ui.Mount</code>.</>,
  },
  {
    n: '02',
    title: 'Lay out',
    body: <>Blinkless parses HTML, cascades 777 implemented CSS properties, and produces a flat <code>layout.Display</code> list in paint order.</>,
  },
  {
    n: '03',
    title: 'Patch',
    body: <>With <code>RetainState: true</code>, clicks and edits mutate elements in place and relayout only the affected subtree.</>,
  },
  {
    n: '04',
    title: 'Paint',
    body: 'Ownframe batches rects, borders, and lines into Kage SDF GPU shaders and draws text, images, and layers onto Ebitengine.',
  },
];

const stops = [
  {
    title: 'No embedded browser',
    text: 'Nothing bundles Chromium or calls into a system WebView. Layout and replay run inside your compiled Go binary.',
  },
  {
    title: 'No JavaScript runtime',
    text: 'Script tags do not execute. Click, input, key, and scroll handlers are plain Go functions with direct access to app state.',
  },
  {
    title: 'No IPC serialization bridge',
    text: 'UI updates do not cross a JSON message bus. Go handlers update state and repaint or patch the display list directly.',
  },
];

const specs = [
  {
    title: 'GPU-batched replay',
    text: <>Rounded fills, borders, and lines batch into Kage SDF shaders across DirectX 11, OpenGL, Metal, and OpenGL ES. Unbatched ops like text, images, and blend layers fall back in exact paint order.</>,
  },
  {
    title: 'Compile-time HTML codegen',
    text: <><code>cmd/ownframegen</code> compiles <code>.html</code> views into zero-reflection Go renderers with typed element IDs, action constants, and a fluent <code>PatchBuilder</code>.</>,
  },
  {
    title: 'Native hosts and accessibility',
    text: <>Desktop windows run on Linux, macOS, and Windows. Android binds via <code>BindMobile</code>. Native bridges expose UIA on Windows, AT-SPI on Linux, and TalkBack on Android.</>,
  },
  {
    title: 'Loopback debug server and pprof',
    text: <>Build with <code>-tags ownframe_debug</code> and set <code>DebugAddr</code> to expose <code>/debug/frame.png</code> screenshots, <code>/debug/ops/all</code> display-list dumps, and full-process <code>/debug/pprof/*</code> profiles covering your app and ownframe together.</>,
  },
];

const compareRows = [
  {
    dim: 'Layout engine',
    electron: 'Bundled Chromium',
    webview: 'System WebView',
    ownframe: 'Blinkless, pure Go',
  },
  {
    dim: 'Event handlers',
    electron: 'JavaScript',
    webview: 'JavaScript + IPC bridge',
    ownframe: 'Go functions in-process',
  },
  {
    dim: 'Small DOM updates',
    electron: 'Browser DOM reconciliation',
    webview: 'Cross-bridge DOM update',
    ownframe: 'In-place PatchElements / PatchBuilder',
  },
  {
    dim: 'Web compatibility',
    electron: 'Full Chromium platform',
    webview: 'Host WebView platform',
    ownframe: 'Supported HTML and CSS subset',
  },
];

export default function Architecture() {
  return <div className="p-page">
    <section id="engine" className="container p-head" aria-labelledby="engine-title">
      <p className="eyebrow">How it works</p>
      <h1 id="engine-title" className="p-title">HTML and CSS in. A native window out.</h1>
      <p className="lede">Write your interface in HTML and CSS. Keep state and handlers in Go. Blinkless computes layout and ownframe paints the display list in the same process.</p>
    </section>

    <section className="p-section" aria-label="Rendering pipeline">
      <div className="container p-block">
        <ol className="p-steps">
          {steps.map((s) => <li key={s.n} className="p-step">
            <span className="p-step-num">{s.n}</span>
            <h2 className="p-step-title">{s.title}</h2>
            <p>{s.body}</p>
          </li>)}
        </ol>
        <figure className="p-diagram" aria-label="Ownframe single-process rendering pipeline diagram">
          <svg viewBox="0 0 980 280" role="img" aria-label="Flowchart showing Go state and HTML/CSS feeding Blinkless (777 CSS properties into 8 DisplayOps), splitting into the Kage SDF batcher and GPU ops and layers, rendering through Ebitengine GPU, and looping back via native events, accessibility, and in-place PatchElements.">
            <defs>
              <marker id="p-arrow" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                <path d="M 1 1.5 L 8.5 5 L 1 8.5" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
              </marker>
            </defs>

            <rect className="p-diag-frame" x="12" y="12" width="956" height="256" rx="10" />
            <text className="p-diag-eyebrow" x="28" y="33">SINGLE GO PROCESS · NO BROWSER · NO JS RUNTIME</text>

            {/* Primary forward edges */}
            <path className="p-diag-edge" d="M 208 104 H 250" markerEnd="url(#p-arrow)" />
            <path className="p-diag-edge p-diag-edge--hl" d="M 440 104 H 466 V 76 H 490" markerEnd="url(#p-arrow)" />
            <path className="p-diag-edge" d="M 440 104 H 466 V 148 H 490" markerEnd="url(#p-arrow)" />
            <path className="p-diag-edge p-diag-edge--hl" d="M 704 76 H 730 V 104 H 754" markerEnd="url(#p-arrow)" />
            <path className="p-diag-edge" d="M 704 148 H 730 V 104 H 754" markerEnd="url(#p-arrow)" />

            {/* Return loop */}
            <path className="p-diag-edge p-diag-edge--dashed" d="M 853 144 V 222 H 666" markerEnd="url(#p-arrow)" />
            <path className="p-diag-edge p-diag-edge--dashed" d="M 318 222 H 120 V 148" markerEnd="url(#p-arrow)" />
            <text className="p-diag-edge-label" x="760" y="213" textAnchor="middle">native events</text>
            <text className="p-diag-edge-label" x="219" y="213" textAnchor="middle">in-place patch</text>

            {/* Node 1: Go state + HTML/CSS */}
            <g className="p-diag-node">
              <rect x="32" y="64" width="176" height="80" rx="8" />
              <text className="p-diag-title" x="120" y="99" textAnchor="middle">Go state + HTML/CSS</text>
              <text className="p-diag-sub" x="120" y="119" textAnchor="middle">ownframegen · ui.Mount</text>
            </g>

            {/* Node 2: Blinkless */}
            <g className="p-diag-node">
              <rect x="254" y="64" width="186" height="80" rx="8" />
              <text className="p-diag-title" x="347" y="99" textAnchor="middle">Blinkless</text>
              <text className="p-diag-sub" x="347" y="119" textAnchor="middle">777 CSS props → 8 ops</text>
            </g>

            {/* Node 3a: Kage SDF batcher */}
            <g className="p-diag-node p-diag-node--hl">
              <rect x="494" y="46" width="210" height="60" rx="8" />
              <text className="p-diag-title" x="599" y="72" textAnchor="middle">Kage SDF batcher</text>
              <text className="p-diag-sub" x="599" y="91" textAnchor="middle">FillRect · StrokeRect · Line</text>
            </g>

            {/* Node 3b: GPU ops & layers */}
            <g className="p-diag-node">
              <rect x="494" y="118" width="210" height="60" rx="8" />
              <text className="p-diag-title" x="599" y="144" textAnchor="middle">GPU ops &amp; layers</text>
              <text className="p-diag-sub" x="599" y="163" textAnchor="middle">Text · Image · Path · Blur</text>
            </g>

            {/* Node 4: Ebitengine GPU */}
            <g className="p-diag-node">
              <rect x="758" y="64" width="190" height="80" rx="8" />
              <text className="p-diag-title" x="853" y="99" textAnchor="middle">Ebitengine GPU</text>
              <text className="p-diag-sub" x="853" y="119" textAnchor="middle">DX11 · GL · Metal · GLES</text>
            </g>

            {/* Feedback node: Events, A11y & PatchElements */}
            <g className="p-diag-node">
              <rect x="318" y="198" width="344" height="48" rx="8" />
              <text className="p-diag-title" x="490" y="218" textAnchor="middle">Events, A11y &amp; PatchElements</text>
              <text className="p-diag-sub" x="490" y="235" textAnchor="middle">Click · Key · Scroll · UIA / AT-SPI / TalkBack</text>
            </g>
          </svg>
        </figure>
      </div>
    </section>

    <section className="p-section" aria-labelledby="stops-title">
      <div className="container p-split">
        <div>
          <h2 id="stops-title" className="p-split-title">Where it stops</h2>
          <p className="p-split-lede">Ownframe is a Go UI library, not a general-purpose web browser.</p>
          <ul className="p-stops">
            {stops.map((item) => <li key={item.title}>
              <h3>{item.title}</h3>
              <p>{item.text}</p>
            </li>)}
          </ul>
        </div>
        <div className="p-spec-cards">
          {specs.map((card) => <article key={card.title} className="p-spec-card">
            <h3>{card.title}</h3>
            <p>{card.text}</p>
          </article>)}
        </div>
      </div>
    </section>

    <section className="p-section" aria-labelledby="shell-compare-title">
      <div className="container p-block">
        <div>
          <h2 id="shell-compare-title" className="p-split-title">Next to browser shells</h2>
          <p className="p-split-lede">Browser wrappers trade memory and startup overhead for the full web platform. Ownframe stays in Go.</p>
        </div>
        <div className="p-table-wrap" role="region" aria-label="Runtime architecture comparison" tabIndex="0">
          <table className="p-table">
            <thead>
              <tr>
                <th scope="col">Dimension</th>
                <th scope="col">Electron</th>
                <th scope="col">Wails / Tauri</th>
                <th scope="col" className="p-col-hl">ownframe</th>
              </tr>
            </thead>
            <tbody>
              {compareRows.map((row) => <tr key={row.dim}>
                <th scope="row">{row.dim}</th>
                <td>{row.electron}</td>
                <td>{row.webview}</td>
                <td className="p-col-hl"><strong>{row.ownframe}</strong></td>
              </tr>)}
            </tbody>
          </table>
        </div>
      </div>
    </section>

    <section className="p-section">
      <div className="container p-cta-strip">
        <p>See measured CPU, GPU replay, and compile-time codegen numbers.</p>
        <div className="p-cta-actions">
          <a href="#compare" className="btn btn-primary">View benchmarks</a>
          <a href="#docs/codegen" className="btn">Read ownframegen docs</a>
        </div>
      </div>
    </section>
  </div>;
}
