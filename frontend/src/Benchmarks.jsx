import React from 'react';
import { repository } from './project';

const benchmarksDoc = `${repository}/blob/master/BENCHMARKS.md`;
const codegenDoc = `${repository}/blob/master/documentation/codegen.md`;

const metrics = [
  {
    n: '176.5 µs',
    t: '1-row DOM patch on 1,000 rows',
    d: 'In-place PatchElements with retained state: 86.6x faster and 537x fewer allocs than a 15.3 ms full rebuild.',
    href: benchmarksDoc,
    source: 'BENCHMARKS.md',
  },
  {
    n: '240+ FPS',
    t: 'GPU-batched replay at 1,136 elements',
    d: 'Holds monitor refresh and clears 240+ FPS with room to spare on Windows DX11 (up to 751 FPS uncapped; 88.3 FPS on Pixel 7).',
    href: benchmarksDoc,
    source: 'BENCHMARKS.md',
  },
  {
    n: '28.2x',
    t: 'ownframegen vs html/template',
    d: 'Compile-time HTML generation renders 1,000 rows in 126.8 µs with 1 alloc, down from 3.57 ms and 26,767 allocs.',
    href: codegenDoc,
    source: 'documentation/codegen.md',
  },
];

const runtimeRows = [
  ['Row windowing scroll (1,000 lines)', '27.4 ns', '0 B / 0', 'Virtual viewport slice in code-view'],
  ['Warm redraw (card / dashboard)', '482 / 545 ns', '0 B / 0', 'Unchanged frame check on retained page'],
  ['Interactive click dispatch', '1.51 µs', '0 B / 0', 'Hit test and Go handler dispatch'],
  ['1-row retained patch (1,000 rows)', '176.5 µs', '77.9 KB / 75', '86.6x faster than 15.28 ms full rebuild'],
  ['GPU-batched replay (1,136 elements, DX11)', '146.2 / 751.4 FPS', '443 B / 7', '144 Hz cap / uncapped (vs 1.3 / 2.4 FPS legacy)'],
  ['Android Pixel 7 GPU replay (240 elements)', '88.3 FPS', 'OpenGL ES', '9.0x faster than 9.8 FPS legacy painters'],
];

const codegenRows = [
  ['HTML gen, 50 rows', '191.3 µs (1,322 allocs)', '6.8 µs (1 alloc)', '28.2x faster'],
  ['HTML gen, 200 rows', '686.2 µs (5,222 allocs)', '26.9 µs (1 alloc)', '25.5x faster'],
  ['HTML gen, 1,000 rows', '3.57 ms (26,767 allocs)', '126.8 µs (1 alloc)', '28.2x faster'],
  ['PatchBuilder, 1 element (200 rows)', '4.24 ms full redraw', '58.3 µs (72 allocs)', '73x faster'],
  ['PatchBuilder, 10 elements batched', '4.24 ms full redraw', '317.2 µs (924 allocs)', '13.4x faster'],
];

export default function Benchmarks() {
  return <div className="p-page">
    <section id="compare" className="container p-head" aria-labelledby="compare-title">
      <p className="eyebrow">Benchmarks</p>
      <h1 id="compare-title" className="p-title">Small updates stay small.</h1>
      <p className="lede">Retained DOM patching, Kage SDF GPU batching, and compile-time <code>ownframegen</code> keep hot paths fast and low-allocation.</p>
    </section>

    <section className="p-section">
      <div className="container p-block">
        <ul className="p-metrics">
          {metrics.map((m) => <li key={m.n} className="p-metric">
            <a href={m.href} className="p-metric-link" title={`View source numbers in ${m.source}`}>
              <span className="p-metric-num">{m.n}</span>
              <h2 className="p-metric-title">{m.t}</h2>
              <p>{m.d}</p>
              <span className="p-metric-ref">{m.source} <span aria-hidden="true">↗</span></span>
            </a>
          </li>)}
        </ul>

        <div className="p-bench-group">
          <div className="p-bench-head">
            <h2 className="p-bench-title">Core runtime and GPU replay</h2>
            <a className="p-bench-ref" href={benchmarksDoc}>BENCHMARKS.md <span aria-hidden="true">↗</span></a>
          </div>
          <p className="p-bench-desc">Highlights from <a href={benchmarksDoc}><code>BENCHMARKS.md</code></a> covering zero-allocation frame paths, retained DOM patching, and batched Kage SDF replay.</p>
          <div className="p-table-wrap" role="region" aria-label="Core runtime and GPU replay benchmarks" tabIndex="0">
            <table className="p-table">
              <thead>
                <tr>
                  <th scope="col">Benchmark</th>
                  <th scope="col" className="p-col-hl">Result</th>
                  <th scope="col">Memory / allocs</th>
                  <th scope="col">Notes</th>
                </tr>
              </thead>
              <tbody>
                {runtimeRows.map(([name, result, mem, notes]) => <tr key={name}>
                  <th scope="row"><a className="p-row-link" href={benchmarksDoc}>{name}</a></th>
                  <td className="p-col-hl p-num"><strong>{result}</strong></td>
                  <td className="p-num">{mem}</td>
                  <td>{notes}</td>
                </tr>)}
              </tbody>
            </table>
          </div>
        </div>

        <div className="p-bench-group">
          <div className="p-bench-head">
            <h2 className="p-bench-title">Compile-time codegen (ownframegen)</h2>
            <a className="p-bench-ref" href={codegenDoc}>documentation/codegen.md <span aria-hidden="true">↗</span></a>
          </div>
          <p className="p-bench-desc">Measured via <code>go test -run=&apos;^$&apos; -bench=. -benchmem ./examples/codegen/...</code> comparing runtime <code>html/template</code> against generated Go renderers and typed <code>PatchBuilder</code> batches.</p>
          <div className="p-table-wrap" role="region" aria-label="ownframegen benchmarks" tabIndex="0">
            <table className="p-table">
              <thead>
                <tr>
                  <th scope="col">Workload</th>
                  <th scope="col">html/template</th>
                  <th scope="col" className="p-col-hl">ownframegen</th>
                  <th scope="col">Delta</th>
                </tr>
              </thead>
              <tbody>
                {codegenRows.map(([name, base, gen, delta]) => <tr key={name}>
                  <th scope="row"><a className="p-row-link" href={codegenDoc}>{name}</a></th>
                  <td className="p-num">{base}</td>
                  <td className="p-col-hl p-num"><strong>{gen}</strong></td>
                  <td className="p-num">{delta}</td>
                </tr>)}
              </tbody>
            </table>
          </div>
        </div>

        <p className="p-note">Measured on Intel Core i7-13700HX, Go 1.26.11 (Linux amd64 and Windows DirectX 11 on RTX 4060 @ 144 Hz), and Pixel 7 (Android OpenGL ES). Full tables and reproduction commands live in <a href={benchmarksDoc}>BENCHMARKS.md</a> and <a href="#docs/codegen">codegen docs</a>.</p>
        <p className="p-links">
          <a href="#engine">How it works</a>
          <span aria-hidden="true">·</span>
          <a href="#docs/compare-electron">Electron comparison</a>
          <span aria-hidden="true">·</span>
          <a href="#docs/why-ownframe">Why ownframe</a>
        </p>
      </div>
    </section>
  </div>;
}
