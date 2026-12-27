import assert from 'node:assert/strict'
import test from 'node:test'
import { EditorState } from '@codemirror/state'
import { history, undo } from '@codemirror/commands'
import { markdown, markdownLanguage } from '@codemirror/lang-markdown'
import { editorKeys, toggleTask } from '../src/lib/editorKeys.ts'

function editor(doc, anchor = doc.length) {
  const view = {
    state: EditorState.create({
      doc, selection: { anchor },
      extensions: [history(), markdown({ base: markdownLanguage })],
    }),
    dispatch(tr) { view.state = view.state.update(tr).state },
  }
  return view
}

test('Ctrl+Space creates and toggles a task on the cursor line only', () => {
  const view = editor('before\n-\nafter', 8)
  for (const mark of ['[ ]', '[x]', '[ ]']) {
    assert.equal(toggleTask(view), true)
    assert.equal(view.state.doc.toString(), 'before\n- ' + mark + ' \nafter')
    assert.equal(view.state.selection.main.head, 13)
  }
})

test('task edits keep the text, indentation, and relative cursor position', () => {
  for (const [before, after] of [
    ['- ', '- [ ] '], ['- foo', '- [ ] foo'], ['  -  中文', '  -  [ ] 中文'],
    ['- [X] foo', '- [ ] foo'], ['- [ ]', '- [x]'], ['- [] abc', '- [x] abc'],
    ['- [ ]读书', '- [x] 读书'], ['- [x](link)', '- [ ] [x](link)'],
    ['> * [x] quoted', '> * [ ] quoted'], ['1. list', '1. [ ] list'],
  ]) {
    const view = editor(before)
    assert.equal(toggleTask(view), true)
    assert.equal(view.state.doc.toString(), after)
    assert.equal(view.state.selection.main.head, after.length)
    assert.equal(undo(view), true)
    assert.equal(view.state.doc.toString(), before)
  }
})

test('text outside lists and fenced examples are unchanged', () => {
  for (const doc of ['', 'text', '---', '- - -', '-abc', '# title', '~~~\n- [x] sample']) {
    const view = editor(doc)
    assert.equal(toggleTask(view), false)
    assert.equal(view.state.doc.toString(), doc)
  }
})

test('Ctrl shortcuts consume keys even when a movement is impossible', () => {
  const view = editor('')
  view.moveToLineBoundary = view.moveVertically = view.moveByChar = range => range
  for (const key of ['a', 'e', 'f', 'b', 'n', 'p', 'Space']) {
    const binding = editorKeys.find((b) => b.key === 'Ctrl-' + key)
    assert.equal(binding.run(view), true)
  }
})
