import { cursorCharBackward, cursorCharForward, cursorLineDown, cursorLineEnd, cursorLineStart, cursorLineUp, deleteToLineEnd, deleteToLineStart, isolateHistory, selectAll, undo } from '@codemirror/commands'
import { ensureSyntaxTree, syntaxTree } from '@codemirror/language'
import { openSearchPanel } from '@codemirror/search'
import { EditorView, type Command, type KeyBinding } from '@codemirror/view'

/** Change only the checkbox, preserving indentation, bullet, and task text. */
export const toggleTask: Command = (view) => {
  const { state } = view
  const { head } = state.selection.main
  const line = state.doc.lineAt(head)
  const bullet = /^[ \t]*(?:>[ \t]*)*(?:[-+*]|\d+[.)])([ \t]+|$)/.exec(line.text)
  if (!bullet || state.readOnly) return false
  const from = line.from + bullet[0].length
  let node = syntaxTree(state).resolve(from, -1)
  while (node.parent) {
    if (node.name === 'FencedCode' || node.name === 'HorizontalRule') return false
    node = node.parent
  }

  const rest = line.text.slice(bullet[0].length)
  const box = /^\[([ xX]?)\](?![(\[])/.exec(rest)
  const to = from + (box?.[0].length ?? 0)
  const mark = box && !box[1].trim() ? '[x]' : '[ ]'
  const gap = !box || (to < line.to && !/^[ \t]/.test(rest.slice(box[0].length)))
  const insert = (bullet[1] ? '' : ' ') + mark + (gap ? ' ' : '')
  // For a bare "-" leave the cursor ready to type the task.
  const changes = state.changes({ from, to, insert })
  view.dispatch({
    changes,
    selection: state.selection.map(changes, 1),
    annotations: isolateHistory.of('full'),
    userEvent: 'input.toggleTask',
    scrollIntoView: true,
  })
  return true
}

const linePrefix = /^[ \t]*(?:>[ \t]*)*(?:(?:[-+*]|\d+[.)])[ \t]+(?:\[[ xX]\][ \t]+)?)?(?:#{1,6}[ \t]+)?/

/** Bold the selection, or remove the bold when all of it already is. */
export const toggleBold: Command = (view) => {
  const { state } = view
  if (state.readOnly) return false
  const { doc } = state
  const { from, to, empty } = state.selection.main

  // Bold cannot span paragraphs or list items, so work line by line, leaving
  // out list/heading markers and outer spaces, which would break the syntax.
  let parts: { from: number; to: number }[] = []
  for (let pos = from; pos <= to;) {
    const line = doc.lineAt(pos)
    const start = Math.max(from, line.from + linePrefix.exec(line.text)![0].length)
    const text = doc.sliceString(start, Math.max(start, Math.min(to, line.to)))
    if (text.trim()) {
      const at = start + text.length - text.trimStart().length
      parts.push({ from: at, to: at + text.trim().length })
    }
    pos = line.to + 1
  }
  if (empty) parts = [{ from, to }]
  if (!parts.length) return false

  const tree = ensureSyntaxTree(state, to, 200) ?? syntaxTree(state)
  const strong: { from: number; to: number; marks: { from: number; to: number }[] }[] = []
  tree.iterate({
    from, to,
    enter({ name, node }) {
      if (name !== 'StrongEmphasis') return
      strong.push({ from: node.from, to: node.to, marks: node.getChildren('EmphasisMark').map((m) => ({ from: m.from, to: m.to })) })
    },
  })

  // The parser rejects some pairs, such as ** next to full-width punctuation.
  // Recognize those literally so that a second press still undoes the first.
  const literalMarks = (p: { from: number; to: number }) => {
    const line = doc.lineAt(p.from)
    const inner = doc.sliceString(p.from + 2, p.to - 2)
    for (const [a, b] of [[p.from - 2, p.to], [p.from, p.to - 2]]) {
      if (a < line.from || b < a + 2 || b + 2 > line.to || (a === p.from && (!inner || inner.includes('**')))) continue
      if (doc.sliceString(a, a + 2) !== '**' || doc.sliceString(b, b + 2) !== '**') continue
      if (strong.some((s) => s.marks.some((m) => m.from === a || m.from === b))) continue
      return [{ from: a, to: a + 2 }, { from: b, to: b + 2 }]
    }
    return null
  }
  const marksOf = (p: { from: number; to: number }) => {
    const around = strong.filter((s) => (empty ? s.from < p.from && s.to > p.to : s.from <= p.from && s.to >= p.to))
    return around.length ? around.flatMap((s) => s.marks) : literalMarks(p)
  }

  const found = parts.map(marksOf)
  const removed = new Map<number, number>()
  const inserted: number[] = []
  if (found.every((marks) => marks)) {
    for (const m of found.flatMap((marks) => marks!)) removed.set(m.from, m.to)
  } else {
    // Absorb bold runs the selection overlaps or adjoins, rather than nesting markers.
    const merged: { from: number; to: number }[] = []
    for (const p of parts.filter((_, i) => !found[i])) {
      const touched = empty ? [] : strong.filter((s) => s.from <= p.to && s.to >= p.from)
      for (const m of touched.flatMap((s) => s.marks)) removed.set(m.from, m.to)
      const next = { from: Math.min(p.from, ...touched.map((s) => s.from)), to: Math.max(p.to, ...touched.map((s) => s.to)) }
      const last = merged[merged.length - 1]
      if (last && next.from < last.to) last.to = Math.max(last.to, next.to)
      else merged.push(next)
    }
    for (const p of merged) inserted.push(p.from, p.to)
  }

  const changes = state.changes([
    ...[...removed].map(([a, b]) => ({ from: a, to: b })),
    ...inserted.map((pos) => ({ from: pos, insert: '**' })),
  ])
  // Keep the same text selected, without the new markers.
  const { anchor, head } = state.selection.main
  const start = empty && inserted.length ? from + 2 : changes.mapPos(from, 1)
  const end = empty ? start : Math.max(start, changes.mapPos(to, -1))
  view.dispatch({
    changes,
    selection: anchor <= head ? { anchor: start, head: end } : { anchor: end, head: start },
    annotations: isolateHistory.of('full'),
    userEvent: 'input.toggleBold',
    scrollIntoView: true,
  })
  return true
}

// CodeMirror's versions join lines when the cursor is already at the boundary;
// these only ever remove text within the line. A selection is deleted as usual.
const deleteToEnd: Command = (view) => {
  const { empty, head } = view.state.selection.main
  return empty && head === view.state.doc.lineAt(head).to ? false : deleteToLineEnd(view)
}
const deleteToStart: Command = (view) => {
  const { empty, head } = view.state.selection.main
  return empty && head === view.state.doc.lineAt(head).from ? false : deleteToLineStart(view)
}

/** Like zz in Vim: scroll the cursor's line to the middle without moving it. */
const centerCursor: Command = (view) => {
  view.dispatch({ effects: EditorView.scrollIntoView(view.state.selection.main.head, { y: 'center' }) })
  return true
}

// Consume the key even at a boundary so Ctrl+A/F cannot fall through to
// select-all/find on Windows.
function ctrl(key: string, command: Command): KeyBinding {
  return {
    key: 'Ctrl-' + key,
    run(view) {
      command(view)
      return true
    },
  }
}

export const editorKeys: KeyBinding[] = [
  ctrl('a', cursorLineStart),
  ctrl('e', cursorLineEnd),
  ctrl('f', cursorCharForward),
  ctrl('b', cursorCharBackward),
  ctrl('n', cursorLineDown),
  ctrl('p', cursorLineUp),
  ctrl('l', centerCursor),
  ctrl('k', deleteToEnd),
  ctrl('u', deleteToStart),
  ctrl('Space', toggleTask),
  { mac: 'Cmd-z', win: 'Alt-z', run: undo, preventDefault: true },
  { mac: 'Cmd-b', win: 'Alt-b', run: toggleBold, preventDefault: true },
  { win: 'Alt-a', run: selectAll },
  { win: 'Alt-f', run: openSearchPanel },
]
