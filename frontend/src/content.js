import { defaultUrlTransform } from 'react-markdown';
import { repository } from './project';
import { displayTextForDocument } from './compareDisplay';

const sources = import.meta.glob('../../documentation/*.md', {
  query: '?raw', import: 'default', eager: true,
});
const extras = import.meta.glob([
  '@examples/readme.md', '@examples/desktop-cat/readme.md',
  '@examples/telegram/android/README.md',
], { query: '?raw', import: 'default', eager: true });

const labels = {
  showcase: 'Example apps',
  'why-ownframe': 'Why ownframe exists',
  'what-we-learned': 'What I Learned',
  'ui-rendering-and-debugging': 'Debugging, screenshots & pprof',
  codegen: 'HTML codegen (ownframegen)',
  'examples-readme': 'Feature example',
  'compare-rust-gpui': 'Rust GPUI',
  'compare-electron': 'Electron',
  'compare-wails': 'Wails',
  'compare-fyne': 'Fyne',
  'compare-gio': 'Gio',
  'compare-mygo': 'MyGo',
  'compare-webview': 'webview_go',
  'compare-ebitengine': 'Ebitengine',
};

const keptSlugs = new Set([
  'showcase', 'examples-readme', 'why-ownframe', 'what-we-learned',
  'ui-rendering-and-debugging',
  'starters', 'builder', 'components',
  'compare-rust-gpui', 'compare-electron',
  'compare-wails', 'compare-fyne', 'compare-gio', 'compare-mygo', 'compare-webview',
  'compare-ebitengine',
]);

const codegenSectionSpecs = [
  { slug: 'codegen', title: 'Quickstart', heading: 'Quickstart:' },
  { slug: 'codegen-why', title: 'Why compile to Go', heading: 'Why compile HTML templates to Go' },
  { slug: 'codegen-benchmarks', title: 'Benchmarks', heading: 'Measured benchmarks' },
  { slug: 'codegen-cli', title: 'CLI flags & -bind', heading: 'Running `cmd/ownframegen`' },
  { slug: 'codegen-syntax', title: 'Template syntax', heading: 'Template syntax' },
  { slug: 'codegen-builder', title: 'Builder & PatchBuilder', heading: 'Using the generated builder' },
];

function splitCodegenDocuments(entry) {
  if (!entry) return [];
  const parts = entry.text.split(/^## /m);
  const intro = parts[0].replace(/^# .+\n+/, '').trim();
  const sections = parts.slice(1).map((part) => {
    const newline = part.indexOf('\n');
    const heading = (newline === -1 ? part : part.slice(0, newline)).trim();
    const body = (newline === -1 ? '' : part.slice(newline + 1)).trim();
    return { heading, body };
  });
  return codegenSectionSpecs.map((spec, index) => {
    const match = sections.find((s) => s.heading.startsWith(spec.heading));
    if (!match) return null;
    const body = index === 0 ? `${intro}\n\n## ${match.heading}\n\n${match.body}` : match.body;
    const h1 = index === 0 ? 'Compile-time HTML codegen (`ownframegen`)' : match.heading;
    const highlighted = body.replace(/^```text\n/gm, '```go\n');
    return {
      path: entry.path,
      slug: spec.slug,
      title: spec.title,
      text: `# ${h1}\n\n${highlighted}`,
    };
  }).filter(Boolean);
}

// import.meta.glob keys an aliased pattern by its resolved path, which depends
// on where the examples checkout sits. Match the known files by suffix instead.
const exampleFiles = ['telegram/android/README.md', 'desktop-cat/readme.md', 'readme.md'];
const exampleRelative = (path) => exampleFiles.find((file) => path.endsWith(`/${file}`));

const markdownDocuments = Object.entries({ ...sources, ...extras }).map(([path, text]) => {
  const example = path.startsWith('../../documentation/') ? null : exampleRelative(path);
  // Example docs keep their old slugs (examples-readme, examples-desktop-cat-readme).
  const slug = example
    ? `examples/${example}`.replace(/\.md$/, '').replaceAll('/', '-').toLowerCase()
    : path.split('/').pop().replace('.md', '').toLowerCase();
  return {
    path: example ? `examples/${example}` : path.replace('../../', ''),
    slug,
    title: text.match(/^# (.+)/m)?.[1] ?? path,
    text: displayTextForDocument(slug, text),
  };
}).map((entry) => ({ ...entry, title: labels[entry.slug] ?? entry.title }));

const codegenDocs = splitCodegenDocuments(markdownDocuments.find((entry) => entry.slug === 'codegen'));

export const documents = [
  ...markdownDocuments.filter((entry) => keptSlugs.has(entry.slug)),
  ...codegenDocs,
  {
    path: 'showcase.md',
    slug: 'showcase',
    title: labels.showcase,
    text: '',
  },
].sort((a, b) => a.title.localeCompare(b.title));

const navigation = [
  {
    title: 'About',
    slugs: ['why-ownframe', 'what-we-learned', 'ui-rendering-and-debugging'],
  },
  {
    title: 'Builder',
    slugs: ['starters', 'builder', 'components'],
  },
  {
    title: 'ownframegen',
    slugs: codegenSectionSpecs.map((spec) => spec.slug),
  },
  {
    title: 'Examples',
    slugs: ['showcase', 'examples-readme'],
  },
  {
    title: 'Comparisons',
    slugs: ['compare-rust-gpui', 'compare-electron', 'compare-wails', 'compare-fyne', 'compare-gio', 'compare-mygo', 'compare-webview', 'compare-ebitengine'],
  },
];

export const documentGroups = navigation.map(({ title, slugs }) => ({
  title,
  documents: slugs.map((slug) => documents.find((entry) => entry.slug === slug)).filter(Boolean),
})).filter((group) => group.documents.length);

const images = import.meta.glob([
  '../../assets/screenshots/**/*.webp', '../../assets/screenshots/**/*.jpg', '../../assets/screenshots/**/*.png',
], { import: 'default', eager: true });
const sourceBase = `${repository}/blob/master/`;
const sourcePath = new URL(sourceBase).pathname;

export function contentUrl(href, document) {
  const safe = defaultUrlTransform(href);
  if (!safe) return '';
  if (/^(https?:|mailto:)/.test(safe) || safe.startsWith('//')) return safe;
  const url = new URL(safe, sourceBase + document.path);
  const path = decodeURIComponent(url.pathname.replace(sourcePath, ''));
  const target = documents.find((entry) => entry.path === path);
  if (target) return `#docs/${target.slug}${url.hash ? '/' + url.hash.slice(1) : ''}`;
  if (path.startsWith('frontend/public/')) {
    return `${import.meta.env.BASE_URL}${path.slice('frontend/public/'.length)}`;
  }
  const image = images[`../../${path}`];
  return image || url.href;
}
