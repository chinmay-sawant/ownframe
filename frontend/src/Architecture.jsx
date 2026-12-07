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
      <div className="container">
        <ol className="p-steps">
          {steps.map((s) => <li key={s.n} className="p-step">
            <span className="p-step-num">{s.n}</span>
            <h2 className="p-step-title">{s.title}</h2>
            <p>{s.body}</p>
          </li>)}
        </ol>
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
