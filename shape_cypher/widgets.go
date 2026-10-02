package main

import (
	"fmt"
	"image"
	"image/color"
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/yohamta/furex/v2"
)

var (
	defaultFace = text.NewGoXFace(basicfont.Face7x13)
)

type ScoreWidgetPack struct {
	nameEntry WidgetEntry
	// Continue here
}

// ENTRY (GENERIC)
type WidgetEntry struct {
	InputText string
	onType    func()
	isFocused bool
	onFocus   func()

	show bool

	onClick               func()
	keyboardInputListener js.Value // Used for mobile keyboard activation
}

func (e *WidgetEntry) Setup() {
	doc := js.Global().Get("document")

	e.keyboardInputListener = doc.Call("createElement", "input")
	e.keyboardInputListener.Set("Type", "text")
	e.keyboardInputListener.Set("id", "hidden-keyboard-input")

	style := e.keyboardInputListener.Get("style")
	style.Set("position", "fixed")
	style.Set("zIndex", "2147483647") // Forces it to sit on the absolute top layer

	// --- TEMPORARY DEBUG STYLES ---
	style.Set("opacity", "0.7")                            // Semi-transparent so you can see through it
	style.Set("backgroundColor", "rgba(255, 255, 0, 0.5)") // Bright yellow highlight
	style.Set("border", "3px solid #ff0000")               // Thick neon-red border
	style.Set("color", "#000000")                          // Black text so you see what you type
	style.Set("fontWeight", "bold")
	// ------------------------------

	style.Set("display", "none")
	e.show = false

	style.Set("fontSize", "16px")
	style.Set("margin", "0px")
	style.Set("padding", "0px")
	style.Set("outline", "none")

	style.Set("left", "300px")
	style.Set("top", "400px")
	style.Set("width", "50px")
	style.Set("height", "15px")

	e.keyboardInputListener.Call("addEventListener", "input", js.FuncOf(func(this js.Value, args []js.Value) any {
		currentText := e.keyboardInputListener.Get("value").String()
		e.InputText = currentText
		return nil
	}))

	doc.Get("body").Call("appendChild", e.keyboardInputListener)
}

func (e *WidgetEntry) setDisplay(show bool) {
	style := e.keyboardInputListener.Get("style")
	if show {
		style.Set("display", "block")
	} else {
		style.Set("display", "none")
	}
}

func (tb *WidgetEntry) Draw(screen *ebiten.Image, frame image.Rectangle, view *furex.View) {
	// Draw the box background

	if tb.isFocused {
		vector.FillRect(screen, float32(frame.Min.X), float32(frame.Min.Y), float32(frame.Dx()), float32(frame.Dy()), color.RGBA{50, 0x00, 100, 0xff}, true)
	} else {
		vector.FillRect(screen, float32(frame.Min.X), float32(frame.Min.Y), float32(frame.Dx()), float32(frame.Dy()), color.RGBA{75, 10, 150, 0xff}, true)
	}

	// Draw the current string inside it
	var display string
	if tb.InputText != "" {
		display = tb.InputText
	} else {
		display = "Enter Your Name"
	}

	textOp := &text.DrawOptions{}
	textOp.GeoM.Scale(15.5, 15.5) // ALWAYS SCALE FIRST
	textOp.GeoM.Translate(
		float64(frame.Min.X), float64(frame.Min.Y),
	)
	textOp.ColorScale.ScaleWithColor(color.White)
	// Game Score, Level, Stats, etc
	text.Draw(
		screen,
		display,
		defaultFace,
		textOp,
	)

}

func (e *WidgetEntry) PositionHTMLInputOverCanvas(frame image.Rectangle) {
	if e.keyboardInputListener.IsUndefined() || e.keyboardInputListener.IsNull() {
		return
	}

	// 1. Get the actual bounding dimensions of your game's canvas element on the webpage
	// canvas := js.Global().Get("document").Call("querySelector", "canvas")
	// rect := canvas.Call("getBoundingClientRect")

	// canvasLeft := rect.Get("left").Float()
	// canvasTop := rect.Get("top").Float()

	// 2. Map your game box layout coordinates to screen pixel coordinates

	// style.Set("left", fmt.Sprintf("%fpx", float32(frame.Min.X)))
	// style.Set("top", fmt.Sprintf("%fpx", float32(frame.Min.Y)))
	// style.Set("width", fmt.Sprintf("%dpx", float32(frame.Dx())))
	// style.Set("height", fmt.Sprintf("%dpx", float32(frame.Dy())))
}

func (entry *WidgetEntry) Update(view *furex.View) {
	// x, y, interacted := getInteraction()

	// Get Focus
	x, y, interacted := getInteraction()
	if interacted {
		if view.Frame().Overlaps(image.Rect(x, y, x+15, y+15)) {
			entry.isFocused = true
			if !entry.keyboardInputListener.IsUndefined() {
				fmt.Println("Focusing on keyboard")
				entry.onClick()
				entry.keyboardInputListener.Call("focus")
			}
		} else {
			entry.isFocused = false
		}
	}
}

// BUTTON (GENERIC)
type widgetButton struct {
	Text       string
	Overlapped bool
	onClick    func()
}

func (btn *widgetButton) Draw(screen *ebiten.Image, frame image.Rectangle, view *furex.View) {
	if btn.Overlapped {
		vector.FillRect(screen, float32(frame.Min.X), float32(frame.Min.Y), float32(frame.Dx()), float32(frame.Dy()), color.RGBA{125, 200, 0, 0xff}, true)
	} else {
		vector.FillRect(screen, float32(frame.Min.X), float32(frame.Min.Y), float32(frame.Dx()), float32(frame.Dy()), color.RGBA{0, 200, 0, 0xff}, true)
	}

	textOp := &text.DrawOptions{}
	textOp.GeoM.Scale(15.5, 15.5) // ALWAYS SCALE FIRST
	textOp.GeoM.Translate(
		float64(frame.Min.X), float64(frame.Min.Y),
	)
	textOp.ColorScale.ScaleWithColor(color.Black)
	// Game Score, Level, Stats, etc
	text.Draw(
		screen,
		btn.Text,
		defaultFace,
		textOp,
	)
}
func (btn *widgetButton) Update(view *furex.View) {
	// fmt.Println("Looking for pressed at coordinates:", view.Frame().Min.X, view.Frame().Min.X)
	x, y, interacted := getInteraction()
	if view.Frame().Overlaps(image.Rect(x, y, x+15, y+15)) {
		btn.Overlapped = true
		if interacted {
			btn.onClick()
		}
	} else {
		btn.Overlapped = false
	}

}
func (btn *widgetButton) HandleButtonPressed(x, y int, t ebiten.TouchID) {
	fmt.Println("Button pressed at coordinates:", x, y)
}
