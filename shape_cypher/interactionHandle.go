package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func getInteraction() (int, int, bool) {
	// For mouse-click
	// Default - used for hovering if using mouse
	x, y := ebiten.CursorPosition()

	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButton0) {
		return x, y, true
	}

	// For touchscreens
	releasedTouches := inpututil.AppendJustReleasedTouchIDs(nil)
	if len(releasedTouches) > 0 {

		lastTouchID := releasedTouches[0]
		x, y := inpututil.TouchPositionInPreviousTick(lastTouchID)
		return x, y, true
	}

	return x, y, false
}
