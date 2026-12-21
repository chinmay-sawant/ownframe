import React, { useEffect, useRef, useState } from 'react';
import ExampleCode from './ExampleCode';
import { builderFiles, codegenFiles, helloBuilderFiles, helloFiles, starterFiles } from './starter';
import { repository, examplesRepository, codeViewerRepository } from './project';
import gopher from '../../assets/brand/gopher.webp';
import telegramPreview from '../../assets/screenshots/android/telegram/telegram-thread.webp';
import telegramPreviewDark from '../../assets/screenshots/android/telegram/telegram-thread-dark.webp';
import wisprPreview from '../../assets/screenshots/demos/wispr-flow.webp';

const showcases = [
  {
    title: 'Code Review',
    tag: 'Desktop Tooling',
    description: 'Browse a workspace, inspect commit history, and compare word-level diffs in a native Go window.',
    image: `${import.meta.env.BASE_URL}demos/code-view.png`,
    alt: 'Code Review application showing git commit graph, file tree, and syntax-highlighted editor.',
    href: codeViewerRepository,
    link: 'View the Go example',
  },
  {
    title: 'Telegram on Android',
    tag: 'Mobile Android',
    description: 'A phone-first chat demo with a pinned composer, Android keyboard support, and light and dark themes.',
    image: telegramPreview,
    alt: 'Telegram demo conversation running on an Android Pixel device in light theme.',
    darkImage: telegramPreviewDark,
    darkAlt: 'Telegram demo conversation running on an Android Pixel device in dark theme.',
    phone: true,
    href: '#docs/showcase/telegram',
    link: 'Build the Android demo',
    liveHref: `${import.meta.env.BASE_URL}demos/telegram/index.html`,
    liveLink: 'Try the live demo (51 MB)',
  },
  {
    title: 'Spotify Player',
    tag: 'Media Application',
    description: 'Play bundled audio, browse your library, and watch CSS animations respond to playback.',
    image: `${import.meta.env.BASE_URL}demos/spotify-still.webp`,
    alt: 'Spotify Player desktop demo with a sidebar and music library.',
    href: `${examplesRepository}/tree/master/spotify-player`,
    link: 'View the Go example',
    liveHref: `${import.meta.env.BASE_URL}demos/spotify-player/index.html`,
    liveLink: 'Try the live demo (includes bundled audio)',
  },
  {
    title: 'Wispr Flow Dashboard',
    tag: 'Productivity Shell',
    description: 'A desktop productivity dashboard with activity charts, a streak calendar, and 13 connected screens.',
    image: wisprPreview,
    alt: 'Wispr Flow dashboard showing speech typing statistics and activity calendar.',
    href: '#docs/showcase/wispr-flow',
    link: 'Explore showcase',
    liveHref: `${import.meta.env.BASE_URL}demos/wispr-flow/index.html`,
    liveLink: 'Try the live demo (52 MB)',
  },

];

function exampleFiles(pattern, starter) {
  if (pattern === 'codegen') return codegenFiles;
  if (pattern === 'builder' && starter === 'hello') return helloBuilderFiles;
  if (starter === 'hello') return helloFiles;
  if (starter === 'split') return starterFiles;
  return builderFiles;
}

function exampleCommand(pattern, starter) {
  if (pattern === 'codegen') return 'go run ./codegen';
  if (pattern === 'builder' && starter === 'hello') return 'go run ./frontend/hello-builder';
  return 'go run .';
}

const installCommand = 'go get github.com/chinmay-sawant/ownframe@v0.0.17';

const values = [
  {
    title: 'No embedded browser',
    text: 'An in-process renderer lays out HTML and CSS and paints it directly. No WebView, no Chromium.',
    icon: <path d="M4 5h16v14H4zM4 9h16" />,
  },
  {
    title: 'Go handlers, HTML templates',
    text: 'Write the page as a template or build the tree in Go. Handlers update state, the page repaints.',
    icon: <path d="M8 8l-4 4 4 4M16 8l4 4-4 4M13.5 6l-3 12" />,
  },
  {
    title: 'One codebase, desktop and Android',
    text: 'Run in a native window on Linux, macOS, and Windows, and bind the same page to an Android view.',
    icon: <path d="M3 6h12v9H3zM8 19h2M17 8h4v11h-4z" />,
  },
];

function Picker({ label, value, onChange, options }) {
  return <div className="h-picker" role="group" aria-label={label}>
    {options.map(([id, text, hint]) => <button key={id} type="button" aria-pressed={value === id}
      disabled={Boolean(hint)} title={hint} onClick={() => onChange(id)}>{text}</button>)}
  </div>;
}

const heroPhrases = ['Build native Go UI', 'Easier UI building in Go', 'Simpler UI in Go'];

export default function Home() {
  const [copyStatus, setCopyStatus] = useState('Copy');
  const [phraseIndex, setPhraseIndex] = useState(0);
  const [hasSwapped, setHasSwapped] = useState(false);
  const [starter, setStarter] = useState('hello');
  const [selectedPattern, setSelectedPattern] = useState('template');
  const [cardThemes, setCardThemes] = useState({});
  // The builder pattern exists only for Hello World.
  const pattern = selectedPattern === 'builder' && starter !== 'hello' ? 'template' : selectedPattern;
  const copyTimer = useRef(null);
  const homeRef = useRef(null);
  const demoUrl = `${import.meta.env.BASE_URL}demo/index.html`;

  useEffect(() => () => clearTimeout(copyTimer.current), []);

  useEffect(() => {
    const root = homeRef.current;
    if (!root || window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches || typeof IntersectionObserver === 'undefined') {
      return undefined;
    }
    const targets = Array.from(root.querySelectorAll('[data-reveal]'));
    const observer = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          entry.target.setAttribute('data-reveal', 'visible');
          observer.unobserve(entry.target);
        }
      }
    }, { threshold: 0.08, rootMargin: '0px 0px -32px 0px' });
    for (const target of targets) {
      if (target.getBoundingClientRect().top < window.innerHeight * 0.95) {
        target.setAttribute('data-reveal', 'visible');
      } else {
        target.setAttribute('data-reveal', 'pending');
        observer.observe(target);
      }
    }
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches) return undefined;
    const timer = setInterval(() => {
      setHasSwapped(true);
      setPhraseIndex((current) => (current + 1) % heroPhrases.length);
    }, 3200);
    return () => clearInterval(timer);
  }, []);

  async function copyCommand() {
    clearTimeout(copyTimer.current);
    try {
      await navigator.clipboard.writeText(installCommand);
      setCopyStatus('Copied');
    } catch {
      setCopyStatus('Select to copy');
    }
    copyTimer.current = setTimeout(() => setCopyStatus('Copy'), 2500);
  }

  const installBox = (label) => <div className="h-install">
    <code>{installCommand}</code>
    <button type="button" onClick={copyCommand} aria-label={label}>{copyStatus}</button>
    <span className="visually-hidden" role="status">{copyStatus === 'Copied' ? 'Install command copied.' : copyStatus === 'Select to copy' ? 'Clipboard unavailable. Select the command to copy it.' : ''}</span>
  </div>;

  // Only the outgoing phrase animates out; any other hidden phrase would flash its exit.
  const previousIndex = (phraseIndex + heroPhrases.length - 1) % heroPhrases.length;

  return <div className="home" ref={homeRef}>
    <section className="h-hero" aria-labelledby="hero-title">
      <div className="container h-hero-inner">
        <h1 id="hero-title">
          <span className="h-flip" aria-label={heroPhrases[0]}>
            {heroPhrases.map((phrase, index) => (
              <span
                key={phrase}
                className={`h-flip-word${index === phraseIndex ? (hasSwapped ? ' is-active is-entering' : ' is-active') : (hasSwapped && index === previousIndex ? ' is-exiting' : '')}`}
                aria-hidden={index !== phraseIndex}
              >
                {phrase}
              </span>
            ))}
          </span>
          <span className="h-hero-static">with HTML and CSS.</span>
        </h1>
        <p className="lede">Ship native desktop and Android interfaces straight from Go. Blinkless computes layout and Ebitengine paints directly on the GPU, with no Chromium, WebView, or JavaScript runtime.</p>
        <div className="h-actions h-actions-center">
          <a href="#start" className="btn btn-primary">Get started</a>
          <a href="#engine" className="btn">How it works</a>
          {installBox('Copy install command')}
        </div>
        <dl className="h-proof" aria-label="Key capabilities">
          <div><dt>Embedded browsers</dt><dd>Zero</dd></div>
          <div><dt>1-row DOM patch</dt><dd>176 µs</dd></div>
          <div><dt>GPU-batched replay</dt><dd>240+ FPS</dd></div>
          <div><dt>ownframegen</dt><dd>28.2x</dd></div>
        </dl>
      </div>
    </section>

    <section id="live-demo" className="h-demo container-wide" aria-labelledby="live-title" data-reveal="">
      <h2 id="live-title" className="visually-hidden">Live demo and source</h2>
      <div className="h-controls">
        <Picker label="Choose a pattern" value={pattern} onChange={setSelectedPattern}
          options={[
            ['template', 'HTML template'],
            ['builder', 'Builder', starter === 'hello' ? '' : 'The builder pattern is available for Hello World only.'],
            ['codegen', 'ownframegen'],
          ]} />
        <Picker label="Choose an example" value={starter} onChange={(id) => {
          setStarter(id);
          if (selectedPattern === 'codegen') setSelectedPattern('template');
        }} options={[['hello', 'Hello World'], ['split', 'Split with friends'], ['builder', 'Builder basics']]} />
      </div>
      <div className="h-demo-grid">
        <div className="h-source">
          <ExampleCode key={`${starter}-${pattern}`} files={exampleFiles(pattern, starter)} initialFile={0} path={pattern === 'codegen' ? 'ownframe-examples/codegen/' : ''} />
        </div>
        <div className="h-preview">
          <div className="h-preview-bar">
            <span>Launch board</span>
            <span className="h-faint">Go · WebAssembly</span>
          </div>
          <iframe className="h-frame" src={demoUrl} loading="lazy"
            title="Interactive Launch board: complete tasks, filter the list, and switch themes"
            width="560" height="640" />
          <div className="h-preview-foot">
            <span>Click a task. Try the filters and theme switch.</span>
            <a href={demoUrl}>Open in its own page <span aria-hidden="true">↗</span></a>
          </div>
        </div>
      </div>
      <p className="h-note h-center">This preview loads about 53 MB of WebAssembly. Desktop and Android apps run in native windows.</p>
    </section>

    <section className="h-values container" aria-label="Why ownframe" data-reveal="">
      <ul>
        {values.map((v, index) => <li key={v.title}>
          <span className="h-value-num">{String(index + 1).padStart(2, '0')}</span>
          <h3>{v.title}</h3>
          <p>{v.text}</p>
        </li>)}
      </ul>
    </section>

    <section id="demos" className="section section-ruled container-wide" aria-labelledby="demos-title" data-reveal="">
      <div className="h-head">
        <p className="eyebrow">Examples</p>
        <h2 id="demos-title">See what you can build</h2>
        <p className="lede">Desktop tools, phone apps, and small experiments. Every example includes its Go source.</p>
      </div>
      <div className="h-grid">
        {showcases.map(demo => {
          const isDark = Boolean(demo.darkImage && cardThemes[demo.title] === 'dark');
          return <article className={`h-card${demo.phone ? ' h-card-phone' : ''}`} key={demo.title}>
            <div className="h-card-media">
              <img src={isDark ? demo.darkImage : demo.image} alt={isDark ? demo.darkAlt : demo.alt} width={demo.phone ? 540 : 1500} height={demo.phone ? 1095 : 900} loading="lazy" decoding="async" />
            </div>
            <div className="h-card-body">
              <div className="h-card-meta">
                <span className="pill">{demo.tag}</span>
                {demo.darkImage && <div className="h-card-theme" role="group" aria-label={`${demo.title} theme preview`}>
                  <button type="button" aria-pressed={!isDark} onClick={() => setCardThemes((prev) => ({ ...prev, [demo.title]: 'light' }))}>Light</button>
                  <button type="button" aria-pressed={isDark} onClick={() => setCardThemes((prev) => ({ ...prev, [demo.title]: 'dark' }))}>Dark</button>
                </div>}
              </div>
              <h3>{demo.title}</h3>
              <p>{demo.description}</p>
              <div className="h-card-links">
                <a href={demo.href}>{demo.link}</a>
                {demo.liveHref && <a href={demo.liveHref}>{demo.liveLink}</a>}
              </div>
            </div>
          </article>;
        })}
      </div>
      <p className="h-note"><a href="#docs/showcase/code-view">Browse all examples in documentation</a>. Product-inspired showcases are unofficial technical demonstrations.</p>
    </section>

    <section id="start" className="section section-ruled h-start container" aria-labelledby="start-title" data-reveal="">
      <div className="h-head">
        <p className="eyebrow">Get started</p>
        <h2 id="start-title">Your first native window</h2>
        <p className="lede">{pattern === 'codegen'
          ? 'Compile view.html into a zero-reflection Go renderer and typed PatchBuilder with cmd/ownframegen.'
          : pattern === 'template'
            ? 'Three short files and one command. The viewer above shows each one.'
            : 'The page is a Go tree. ui.Mount renders it, the host holds the state, and View.Update rebuilds it after a click.'}</p>
      </div>
      <ol className="h-steps">
        <li>
          <h3>Install ownframe</h3>
          <p>Run this in your Go module.</p>
          {installBox('Copy starter install command')}
        </li>
        <li>
          <h3>{pattern === 'template' ? 'Keep the three files together' : 'Build the tree in Go'}</h3>
          <p>{pattern === 'template'
            ? <>Save <code>main.go</code>, <code>template.html</code>, and <code>style.css</code> in one directory. Go embeds the HTML and CSS into your app.</>
            : <><code>main.go</code> is the whole page, with no template file.</>}</p>
          <a href="#live-demo" className="h-link">Open the source viewer</a>
        </li>
        <li>
          <h3>Run it</h3>
          <p>{starter === 'hello' ? 'Click the button to see a Go handler update the page.' : starter === 'split' ? 'Choose friends, enter a bill, and calculate each share.' : 'Flip the toggle and switch to see host-owned state re-render the card.'}</p>
          <div className="h-install"><code>{exampleCommand(pattern, starter)}</code></div>
        </li>
      </ol>
    </section>

    <section id="mobile" className="h-mobile container" aria-labelledby="mobile-title" data-reveal="">
      <div>
        <p className="eyebrow">Android</p>
        <h2 id="mobile-title">Take the same interface to Android</h2>
      </div>
      <div>
        <p className="lede">BindMobile connects your page to Ebitengine&apos;s Android view. Reuse your HTML, CSS, and Go handlers across desktop and mobile, with touch scrolling, camera and photo picker integration, and soft keyboard insets.</p>
        <a href="#docs/showcase/telegram" className="h-link">Build the Android demo <span aria-hidden="true">→</span></a>
      </div>
    </section>

    <section className="h-cta container" aria-labelledby="cta-title" data-reveal="">
      <div className="h-cta-brand">
        <img className="h-mascot" src={gopher} width="44" height="44" alt="The blue ownframe mascot waving hello" />
        <h2 id="cta-title">Build your first window today.</h2>
      </div>
      <div className="h-actions h-actions-center">
        <a href="#start" className="btn btn-primary">Get started</a>
        <a href={repository} className="btn">View on GitHub</a>
      </div>
    </section>
  </div>;
}
