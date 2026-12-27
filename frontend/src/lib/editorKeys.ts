import { cursorCharBackward, cursorCharForward, cursorLineDown, cursorLineEnd, cursorLineStart, cursorLineUp, isolateHistory, selectAll, undo } from '@codemirror/commands'
import { syntaxTree } from '@codemirror/language'
import { openSearchPanel } from '@codemirror/search'
import type { Command, KeyBinding } from '@codemirror/view'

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
  ctrl('Space', toggleTask),
  { mac: 'Cmd-z', win: 'Alt-z', run: undo, preventDefault: true },
  { win: 'Alt-a', run: selectAll },
  { win: 'Alt-f', run: openSearchPanel },
]
