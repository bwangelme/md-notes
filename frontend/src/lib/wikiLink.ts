import { ensureSyntaxTree, syntaxTree } from '@codemirror/language'
import type { EditorState } from '@codemirror/state'

const unescape = (s: string) => s.replace(/\\([!-/:-@[-`{-~])/g, '$1')

/** Destination of the link that holds the cursor or the whole selection. */
export function linkAt(state: EditorState): string | null {
  const { from, to } = state.selection.main
  const tree = ensureSyntaxTree(state, state.doc.lineAt(to).to, 200) ?? syntaxTree(state)
  for (const side of [1, -1] as const) {
    for (let node = tree.resolveInner(from, side); ; node = node.parent!) {
      if (node.from <= from && node.to >= to) {
        const inLink = node.name === 'Link'
        const url = inLink ? node.getChild('URL') : node.name === 'URL' && node.parent?.name !== 'Link' && node.parent?.name !== 'Image' ? node : null
        if (url) {
          const text = unescape(state.sliceDoc(url.from, url.to).replace(/^<(.*)>$/, '$1'))
          // Bare addresses may leave out the scheme.
          if (inLink || /^[a-z][a-z\d+.-]*:/i.test(text)) return text
          return (text.includes('@') ? 'mailto:' : 'https://') + text
        }
      }
      if (!node.parent) break
    }
  }
  return null
}

/** Turns selected text into a link to a note, or to a folder if it ends in "/". */
export function linkFor(text: string): { href: string; markdown: string } | null {
  const parts = text.split('/').map((s) => s.trim())
  const isDir = parts[parts.length - 1] === ''
  if (isDir) parts.pop()
  if (!parts.some(Boolean)) return null
  let target = parts.join('/')
  if (isDir) target += '/'
  else if (!/\.(md|markdown|txt)$/i.test(target)) target += '.md'
  // Only what would end the link or change its meaning; other text stays readable.
  const href = target.replace(/[\s%()<>#?\\]/g, (c) => c === '(' ? '%28' : c === ')' ? '%29' : encodeURIComponent(c))
  return { href, markdown: `[${text.replace(/[\\[\]]/g, '\\$&')}](${href})` }
}
