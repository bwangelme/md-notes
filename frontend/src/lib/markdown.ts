import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js/lib/common'
import { resolveLink } from './paths'

export interface Heading {
  level: number
  text: string
  /** Zero-based line in the source. */
  line: number
}

export interface Rendered {
  html: string
  headings: Heading[]
}

const md = new MarkdownIt({
  html: true,
  linkify: true,
  highlight: (code, lang) =>
    lang && hljs.getLanguage(lang) ? hljs.highlight(code, { language: lang, ignoreIllegals: true }).value : '',
})

// Bare file names such as "readme.md" are not web addresses.
md.linkify.set({ fuzzyLink: false })

// Tag blocks with their source line for scroll sync, and turn "[ ] " at the
// start of list items into checkboxes.
md.core.ruler.push('annotate', (state) => {
  const { tokens } = state
  tokens.forEach((token, i) => {
    if (token.map && token.type !== 'inline') token.attrSet('data-line', String(token.map[0]))
    if (token.type !== 'inline' || tokens[i - 2]?.type !== 'list_item_open') return
    const first = token.children?.[0]
    const box = first?.type === 'text' && /^\[([ xX]?)\](?![(\[])\s*/.exec(first.content)
    if (!first || !box) return
    first.content = first.content.slice(box[0].length)
    tokens[i - 2].attrJoin('class', box[1].trim() ? 'task done' : 'task')
  })
})

const purifier = DOMPurify()
let currentNote = ''
purifier.addHook('afterSanitizeAttributes', (node) => {
  const src = node.nodeName === 'IMG' && node.getAttribute('src')
  if (!src || /^([a-z][a-z\d+.-]*:|\/\/)/i.test(src)) return
  const path = resolveLink(currentNote, src)
  if (path === null) node.removeAttribute('src')
  else node.setAttribute('src', '/_notes/' + path.split('/').map(encodeURIComponent).join('/'))
})

/** Blanks out YAML front matter, keeping its lines so that numbering stays right. */
function hideFrontMatter(text: string): string {
  const m = /^\uFEFF?---[ \t]*\n[\s\S]*?\n---[ \t]*(?=\n|$)/.exec(text)
  return m ? m[0].replace(/[^\n]/g, '') + text.slice(m[0].length) : text
}

export function render(text: string, notePath: string): Rendered {
  const env = {}
  const tokens = md.parse(hideFrontMatter(text), env)
  const headings: Heading[] = []
  tokens.forEach((token, i) => {
    if (token.type !== 'heading_open' || !token.map) return
    const inline = tokens[i + 1].children ?? []
    const label = inline.map((t) => (t.type === 'softbreak' ? ' ' : t.type === 'html_inline' ? '' : t.content)).join('').trim()
    headings.push({ level: Number(token.tag.slice(1)), text: label, line: token.map[0] })
  })
  currentNote = notePath
  const html = purifier.sanitize(md.renderer.render(tokens, md.options, env), {
    FORBID_TAGS: ['style', 'form', 'input', 'button', 'textarea', 'select', 'dialog'],
    FORBID_ATTR: ['id', 'name', 'popover'],
  })
  return { html, headings }
}

/** GitHub-style anchor for a heading, for links like [x](#some-title). */
export function slug(text: string): string {
  return text.trim().toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, '').replace(/\s/g, '-')
}
