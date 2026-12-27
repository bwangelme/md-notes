package main

import (
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// eventFlush asks the frontend to save and then call NotesService.Quit.
const eventFlush = "app:flush"

// quitGuard holds back closing the app while the editor has unsaved text.
type quitGuard struct {
	dirty    atomic.Bool
	quitting atomic.Bool
}

func (g *quitGuard) setDirty(dirty bool) { g.dirty.Store(dirty) }

// allow reports whether the app may close right away. If not, the frontend is
// told to save first and will quit by itself.
func (g *quitGuard) allow() bool {
	if g.quitting.Load() || !g.dirty.Load() {
		return true
	}
	application.Get().Event.Emit(eventFlush)
	return false
}

func (g *quitGuard) now() {
	g.quitting.Store(true)
	application.Get().Quit()
}
