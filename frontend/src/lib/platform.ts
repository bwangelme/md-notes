export const isMac = /Mac/i.test(navigator.platform)

/** Label of the app's modifier key: Cmd on macOS, Alt on Windows. */
export const modLabel = isMac ? '⌘' : 'Alt+'

/** Match the app modifier with the requested Shift state, excluding AltGr. */
export function hasMod(e: KeyboardEvent, shift = false): boolean {
  if (e.shiftKey !== shift) return false
  return isMac
    ? e.metaKey && !e.ctrlKey && !e.altKey
    : e.altKey && !e.ctrlKey && !e.metaKey
}

/** Keys pressed while an input method is composing belong to it, not to us. */
export function isComposing(e: KeyboardEvent): boolean {
  return e.isComposing || e.keyCode === 229
}
