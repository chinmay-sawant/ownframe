import React, { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import Markdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import rehypeRaw from 'rehype-raw';
import rehypeSlug from 'rehype-slug';
import rehypeHighlight from 'rehype-highlight';
import { documents, documentGroups, contentUrl } from './content';
import { showcaseIntro, showcaseSections } from './showcase';

// useReducedMotion reports the reduced motion preference and follows it when
// the reader changes it while the page is open.
function useReducedMotion() {
  const [reduced, setReduced] = useState(() => Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches));
  useEffect(() => {
    const query = window.matchMedia?.('(prefers-reduced-motion: reduce)');
    if (!query) return undefined;
    const onChange = (event) => setReduced(event.matches);
    query.addEventListener('change', onChange);
    return () => query.removeEventListener('change', onChange);
  }, []);
  return reduced;
}

// ShowcasePreview shows an animated WebP preview that plays on its own. Pausing
// swaps in the still poster, and a reader who asked for reduced motion gets the
// poster by default. The image keeps its alt text because it carries the preview.
function ShowcasePreview({ media, doc, onOpen }) {
  const reduced = useReducedMotion();
  const [playing, setPlaying] = useState(!reduced);
  const poster = contentUrl(media.src, doc);

  useEffect(() => {
    if (reduced) setPlaying(false);
  }, [reduced]);

  return <>
    <button type="button" className="gallery-open" aria-label={`Open media: ${media.alt}`}
      aria-haspopup="dialog" onClick={onOpen}>
      <img src={playing ? `${import.meta.env.BASE_URL}${media.animated}` : poster}
        alt={media.alt} decoding="async"
        width={media.width} height={media.height}
        style={{ width: media.nativeDisplay
          ? `min(100%, calc(${media.width}px / var(--site-scale, 1)))`
          : `min(100%, ${media.width}px)` }} />
    </button>
    <button type="button" className="showcase-media-control" onClick={() => setPlaying(!playing)}>
      <svg className="media-control-icon" viewBox="0 0 24 24" width="14" height="14" fill="currentColor" aria-hidden="true">
        {playing
          ? <path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z" />
          : <path d="M8 5v14l11-7z" />}
      </svg>
      <span>{playing ? 'Pause preview' : 'Play preview'}</span>
    </button>
  </>;
}

// CopyablePre wraps rendered markdown code fences with a top-right Copy button.
function CopyablePre({ children, ...props }) {
  const preRef = useRef(null);
  const [status, setStatus] = useState('Copy');
  const timer = useRef(null);

  useEffect(() => () => clearTimeout(timer.current), []);

  async function onCopy() {
    const text = preRef.current?.textContent ?? '';
    if (!text) return;
    clearTimeout(timer.current);
    try {
      await navigator.clipboard.writeText(text);
      setStatus('Copied');
    } catch {
      setStatus('Failed');
    }
    timer.current = setTimeout(() => setStatus('Copy'), 2000);
  }

  return <div className="md-code-wrap">
    <button type="button" className="md-code-copy" onClick={onCopy} aria-label="Copy code block">{status}</button>
    <pre ref={preRef} {...props}>{children}</pre>
  </div>;
}

export default function Documentation({ hash }) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [lightbox, setLightbox] = useState(null);
  const [query, setQuery] = useState('');
  const isMac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad|iPod/i.test(navigator.userAgent);
  const contentPane = useRef(null);
  const menuButton = useRef(null);
  const searchInput = useRef(null);
  const [, rawSlug = 'showcase', anchor] = hash.split('/');
  const slug = rawSlug === 'readme' ? 'showcase' : rawSlug;
  const entryHref = (entry) => (
    entry.slug === 'showcase'
      ? `#docs/showcase/${showcaseSections[0].id}`
      : entry.anchor
        ? `#docs/${entry.slug}/${entry.anchor}`
        : `#docs/${entry.slug}`
  );
  const activeGroupTitle = documentGroups.find((group) => group.documents.some((entry) => entry.slug === slug))?.title;
  const [openGroups, setOpenGroups] = useState(() => new Set(activeGroupTitle ? [activeGroupTitle] : []));
  const lastHashByGroup = useRef(activeGroupTitle ? { [activeGroupTitle]: hash } : {});
  const doc = documents.find((entry) => entry.slug === slug);
  const isShowcase = doc?.slug === 'showcase';
  const activeShowcase = showcaseSections.some((entry) => entry.id === anchor) ? anchor : showcaseSections[0].id;
  const showcase = isShowcase ? showcaseSections.find((entry) => entry.id === activeShowcase) : null;
  const text = doc?.text;
  useEffect(() => {
    if (!activeGroupTitle) return;
    lastHashByGroup.current[activeGroupTitle] = hash;
    setOpenGroups((prev) => (prev.has(activeGroupTitle) ? prev : new Set([...prev, activeGroupTitle])));
  }, [activeGroupTitle, hash]);
  useEffect(() => {
    setMenuOpen(false);
    setLightbox(null);
    if (isShowcase) {
      window.scrollTo(0, 0);
      return;
    }
    const pane = contentPane.current;
    const target = anchor && pane.querySelector(`#${CSS.escape(anchor)}`);
    if (target) target.scrollIntoView();
    else window.scrollTo(0, 0);
  }, [hash, anchor, isShowcase]);

  useEffect(() => {
    if (!lightbox) return;
    const step = (direction) => setLightbox((box) => box && {
      ...box, index: (box.index + direction + box.items.length) % box.items.length,
    });
    const onKey = (event) => {
      if (event.key === 'Escape') setLightbox(null);
      if (event.key === 'ArrowRight') step(1);
      if (event.key === 'ArrowLeft') step(-1);
    };
    window.addEventListener('keydown', onKey);
    const previous = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => {
      window.removeEventListener('keydown', onKey);
      document.body.style.overflow = previous;
    };
  }, [lightbox]);

  const openLightbox = (index) => {
    const items = showcase.media.map((media) => {
      const poster = contentUrl(media.src, doc);
      const src = media.animated ? `${import.meta.env.BASE_URL}${media.animated}` : poster;
      return {
        ...media,
        src,
        poster,
        width: media.width,
        height: media.height,
        resolution: `${media.width} × ${media.height}`,
      };
    });
    if (items.length) setLightbox({ items, index });
  };

  useEffect(() => {
    const onShortcut = (event) => {
      const isCmdK = (event.metaKey || event.ctrlKey) && (event.key.toLowerCase() === 'k' || event.code === 'KeyK');
      const isSlash = event.key === '/' && !event.metaKey && !event.ctrlKey && !event.altKey
        && !['INPUT', 'TEXTAREA'].includes(document.activeElement?.tagName);
      if (isCmdK || isSlash) {
        event.preventDefault();
        event.stopPropagation();
        setMenuOpen(true);
        searchInput.current?.focus();
      }
    };
    window.addEventListener('keydown', onShortcut, true);
    return () => window.removeEventListener('keydown', onShortcut, true);
  }, []);

  const trimmedQuery = query.trim().toLowerCase();
  const visibleGroups = trimmedQuery
    ? documentGroups
      .map((group) => ({
        ...group,
        documents: group.documents.filter((entry) =>
          entry.title.toLowerCase().includes(trimmedQuery)
          || entry.slug.toLowerCase().includes(trimmedQuery)
          || group.title.toLowerCase().includes(trimmedQuery)),
      }))
      .filter((group) => group.documents.length > 0)
    : documentGroups;

  const components = {
    pre: CopyablePre,
    table: ({ children, className }) => <div className={`markdown-table-scroll${className ? ` ${className}-scroll` : ''}`}>
      <table className={className}>{children}</table>
    </div>,
    img: ({ src, alt = '', title, width, height }) => {
      const w = Number(width);
      const h = Number(height);
      const fixed = Number.isFinite(w) && w > 0 && Number.isFinite(h) && h > 0;
      return <img src={src} alt={alt} title={title}
        width={fixed ? w : undefined} height={fixed ? h : undefined}
        style={fixed ? { maxWidth: `min(${w}px, 100%)`, maxHeight: `${h}px`, margin: '0 auto' } : undefined}
        loading="lazy" decoding="async" />;
    },
  };

  const markdownProps = {
    remarkPlugins: [remarkGfm],
    rehypePlugins: [rehypeRaw, rehypeSlug, rehypeHighlight],
    urlTransform: (url) => contentUrl(url, doc),
    components,
  };
  const lightboxItem = lightbox?.items[lightbox.index];

  return <div className="docs-layout">
    <aside data-open={menuOpen} onKeyDown={(event) => {
      if (event.key === 'Escape' && menuOpen) {
        setMenuOpen(false);
        menuButton.current.focus();
      }
    }}>
      <button ref={menuButton} className="docs-menu-toggle" type="button" aria-expanded={menuOpen}
        aria-controls="documentation-topics" onClick={() => setMenuOpen(!menuOpen)}>
        <span>Browse documentation</span>
      </button>
      <nav id="documentation-topics" className="docs-nav" aria-label="Documentation topics"
        onClick={(event) => { if (event.target.closest('a')) setMenuOpen(false); }}>
        <div className="docs-search">
          <input
            ref={searchInput}
            type="text"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Escape') {
                setQuery('');
                event.currentTarget.blur();
              } else if (event.key === 'Enter' && visibleGroups.length > 0) {
                const first = visibleGroups[0].documents[0];
                if (first) {
                  location.hash = entryHref(first);
                  setMenuOpen(false);
                }
              }
            }}
            placeholder="Filter docs..."
            aria-label="Filter documentation"
          />
          {query
            ? <button type="button" className="docs-search-clear" aria-label="Clear filter" onClick={() => {
              setQuery('');
              searchInput.current?.focus();
            }}>×</button>
            : <kbd className="docs-search-kbd" aria-hidden="true">{isMac ? '⌘K' : 'Ctrl K'}</kbd>}
        </div>
        {visibleGroups.length === 0 && <p className="docs-search-empty">No matching docs.</p>}
        {visibleGroups.map((group) => <details key={group.title} className="docs-nav-group"
          open={trimmedQuery ? true : openGroups.has(group.title)}
          onToggle={(event) => {
            if (trimmedQuery) return;
            const isOpen = event.currentTarget.open;
            setOpenGroups((prev) => {
              if (prev.has(group.title) === isOpen) return prev;
              const next = new Set(prev);
              if (isOpen) next.add(group.title);
              else next.delete(group.title);
              return next;
            });
          }}>
            <summary onClick={() => {
              if (openGroups.has(group.title) || !group.documents.length) return;
              const nextHash = lastHashByGroup.current[group.title] || entryHref(group.documents[0]);
              if (location.hash !== nextHash) location.hash = nextHash;
            }}>{group.title}</summary>
            <div className="docs-nav-links">
              {group.documents.map((entry) => {
                const isCurrent = entry.slug !== 'showcase' && slug === entry.slug && (entry.anchor ? anchor === entry.anchor : !anchor);
                return <div key={`${entry.slug}/${entry.anchor ?? ''}`} className="docs-nav-entry">
                  <a href={entryHref(entry)}
                    aria-current={isCurrent ? 'page' : undefined}
                    className={slug === 'showcase' && entry.slug === 'showcase' ? 'docs-nav-parent active' : 'docs-nav-parent'}>
                    {entry.title}
                  </a>
                </div>;
              })}
            </div>
          </details>)}
      </nav>
    </aside>
    <article ref={contentPane} className={`markdown docs-content${isShowcase ? ' showcase-page' : ''}`}>
      {isShowcase && <nav className="showcase-picker" aria-label="Example apps">
        {showcaseSections.map((section) => <a key={section.id}
          href={`#docs/showcase/${section.id}`}
          aria-current={activeShowcase === section.id ? 'true' : undefined}>
          {section.title}
        </a>)}
      </nav>}
      {doc ? isShowcase ? <>
        <h1>{doc.title}</h1>
        <p className="docs-lead">{showcaseIntro}</p>
        <h2>{showcase.title}</h2>
        <Markdown {...markdownProps}>{showcase.before}</Markdown>
        <div className={`showcase-media-grid showcase-media-grid--${showcase.layout}`}>
          {showcase.media.map((media, index) => <figure key={media.src}
            className={`showcase-media${media.wide ? ' showcase-media--wide' : ''}`}>
            {media.autoplayPreview ? <ShowcasePreview media={media} doc={doc}
              onOpen={() => openLightbox(index)} /> : <button type="button" className="gallery-open"
              aria-label={`Open media: ${media.alt}`} aria-haspopup="dialog" onClick={() => openLightbox(index)}>
              <img src={contentUrl(media.src, doc)} alt={media.alt} width={media.width} height={media.height}
                loading="lazy" decoding="async" style={{ width: media.nativeDisplay
                  ? `min(100%, calc(${media.width}px / var(--site-scale, 1)))`
                  : `min(100%, ${media.width}px)` }} />
            </button>}
            <figcaption>{media.caption}</figcaption>
          </figure>)}
        </div>
        <Markdown {...markdownProps}>{showcase.after}</Markdown>
      </> : <Markdown {...markdownProps}>{text}</Markdown>
        : <><h1>Document not found</h1><p><a href={`#docs/showcase/${showcaseSections[0].id}`}>Open the example apps</a></p></>}
    </article>
    {lightboxItem && createPortal(<div className="lightbox-backdrop" onClick={() => setLightbox(null)}>
      <div className="lightbox-card" role="dialog" aria-modal="true"
        aria-label={`Expanded media: ${lightboxItem.alt}`}>
        <img key={lightboxItem.src}
          src={lightboxItem.src} alt={lightboxItem.alt}
          width={lightboxItem.width} height={lightboxItem.height}
          onClick={(event) => event.stopPropagation()} />
        <div className="lightbox-bar" onClick={(event) => event.stopPropagation()}>
          {lightbox.items.length > 1 && <button type="button" className="lightbox-prev" aria-label="Show previous media"
            onClick={() => setLightbox((box) => box && {
              ...box, index: (box.index - 1 + box.items.length) % box.items.length,
            })}>‹</button>}
          <p className="lightbox-caption">{lightboxItem.alt}
            {lightbox.items.length > 1 && `\u00a0·\u00a0${lightbox.index + 1} / ${lightbox.items.length}`}</p>
          {lightboxItem.resolution && <span className="lightbox-resolution">{lightboxItem.resolution}</span>}
          {lightbox.items.length > 1 && <button type="button" className="lightbox-next" aria-label="Show next media"
            onClick={() => setLightbox((box) => box && {
              ...box, index: (box.index + 1) % box.items.length,
            })}>›</button>}
          <button type="button" className="lightbox-close" aria-label="Close expanded media"
            autoFocus onClick={() => setLightbox(null)}>×</button>
        </div>
      </div>
    </div>, document.body)}
  </div>;
}
