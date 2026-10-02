package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"log"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/ebitengine/debugui"
	"github.com/yohamta/furex/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
)

const ()

// Textures
var (
	gameInstance *Game
	gameLoaded   = false

	texturePacks     = map[string][]string{}
	BLOCKTEXTURESIZE = [2]int{1, 2}

	GAMEOFFSET = [2]float64{450.0, 500.0}

	// js variables
	jsOutQueue  Queue[map[string]any]
	playerName  string
	playerScore int
)

type Shape struct {
	ID int
	x  float32
	y  float32
}

type Sequence struct {
	content    [4]Shape
	isOptional bool
	isLegit    bool
	// Only applies to IO
	showShapes bool
}

type Cell struct {
	cypher []int

	texRef  string
	GeoM    *ebiten.GeoM
	isShown bool
	imgW    int
	imgH    int

	isOptional    bool
	isLegitCypher bool
}

func newCell(cellType int, gridPos [2]int, isLegitOption bool, cypher []int) *Cell {
	var geoM ebiten.GeoM

	if cellType == 0 {

		// gems on blocks
		blockScale := []float64{2.25, 1.5}
		BLOCKSIZE := []float64{1024 * blockScale[0], 650 * blockScale[1]}

		x := GAMEOFFSET[0] + float64(BLOCKSIZE[0]*float64(gridPos[1]))
		y := GAMEOFFSET[1] + float64(BLOCKSIZE[1]*float64(gridPos[0]))

		geoM.Scale(blockScale[0], blockScale[1])
		geoM.Translate(x, y)

		return &Cell{cypher: cypher, isShown: true, isOptional: false, isLegitCypher: true, texRef: texturePacks["block"][1], GeoM: &geoM}
	} else {
		CYTHERGRIDOFFSET := 550.0

		cytherBlockScale := []float64{1.75, 1.5}
		CYTHERBLOCKSIZE := []float64{1024 * cytherBlockScale[0], 512 * cytherBlockScale[1]}
		cytherBlockSpacing := 750.0

		x := GAMEOFFSET[0] + float64(CYTHERBLOCKSIZE[0]*float64(gridPos[1])) + cytherBlockSpacing
		y := GAMEOFFSET[1] + float64(CYTHERBLOCKSIZE[1]*float64(gridPos[0])) + CYTHERGRIDOFFSET

		// Draw cell around/behind text
		geoM.Scale(cytherBlockScale[0], cytherBlockScale[1])
		geoM.Translate(x, y)

		if cellType == 1 {
			// Cypher Cell

			return &Cell{cypher: cypher, isShown: false, isOptional: false, isLegitCypher: true, texRef: texturePacks["block"][2], GeoM: &geoM, imgW: 1024, imgH: 512}
		} else {
			// Optional Cell
			return &Cell{cypher: cypher, isShown: false, isOptional: true, isLegitCypher: isLegitOption, texRef: texturePacks["block"][2], GeoM: &geoM, imgW: 1024, imgH: 512}
		}
	}

}

type Game struct {
	gameState string

	// Widgets
	widgetBuf *ebiten.Image
	gameUI    *furex.View
	nameEntry *WidgetEntry
	shareBtn  *widgetButton
	returnBtn *widgetButton

	// Font
	fontFace text.Face
	debugui  debugui.DebugUI
	textSrc  *text.GoTextFaceSource

	// Audio
	soundPlayers map[string][]byte

	// Screen
	screenWidth  int
	screenHeight int
	scaleW       int
	scaleH       int

	// Textures
	textures map[string]*ebiten.Image
	// Category: [texture1, tex2, ...]

	show                 bool
	ORIGINAL_SHAPE_CODES [4]int

	// Each cell should contain an ID of what Sequence is in it (if showShapes, is IO and must draw shapes else, show new indices)
	grid    [][]*Cell
	cyphers [1]Sequence

	choiceMade  bool
	level       int64
	playerScore int64
	streak      int64
	// Just used to determine whether to increase or decrease level
	_levelStreak int64
	_levelScore  int64

	_gameTime    float64
	_timeElapsed float64
	// Used for delays - such as when changing a level
	_timeCapture float64
}

func NewGame() *Game {
	// Instantiate
	game := &Game{
		gameState:    "MENU",
		grid:         make([][]*Cell, 0),
		soundPlayers: make(map[string][]byte),

		nameEntry: &WidgetEntry{
			onClick: func() {
				// js.Global().Get("document").Call("getElementById", "hidden-keyboard-input").Call("focus")
			}},
		shareBtn: &widgetButton{
			Text:    "Share",
			onClick: func() {},
		},
		returnBtn: &widgetButton{
			Text:    "Return",
			onClick: func() {},
		},
	}

	// Widget Handlers
	game.nameEntry.Setup()

	game.shareBtn.onClick = func() {
		inputtedPlayerName := game.nameEntry.InputText
		fmt.Println(fmt.Sprintf("Sharing %s: %d", inputtedPlayerName, playerScore))
		jsOutQueue = append(jsOutQueue, map[string]any{
			"name":  inputtedPlayerName,
			"score": playerScore,
		})
	}

	game.returnBtn.onClick = func() {
		game.gameState = "MENU"
		// Hide HTML Entry
		game.nameEntry.setDisplay(false)
	}

	// Call Initial Setup
	game.Setup()

	return game
}

func (g *Game) spawnSound(name string) {
	decodedBytes, ok := g.soundPlayers[name]
	if !ok {
		fmt.Println("COULD NOT FOUND SOUND IN LOADED AUDIO!")
		return
	}
	reader := bytes.NewReader(decodedBytes)
	soundPlayer, err := audioContext.NewPlayer(reader)
	if err != nil {
		log.Fatal()
	}

	soundPlayer.Play()
}

func (g *Game) Update() error {

	x, y, interacted := getInteraction()

	if g.gameState == "MENU" {
		if interacted {
			g.gameState = "PLAY"
			g.Refresh()
		}
	} else if g.gameState == "SCORE" {
		playerScore = int(g.playerScore)
		g.gameUI.Update()

	} else if g.gameState == "PLAY" {

		// Time
		tps := ebiten.ActualTPS()
		if tps > 0 {
			g._timeElapsed += 1.0 / tps
		}

		if g._timeElapsed > g._gameTime {
			// Game Over
			g.gameState = "SCORE"
			g.nameEntry.setDisplay(true)
		}

		// UI
		if !g.choiceMade {

			// fmt.Print("Clicked at: ")
			// fmt.Print(mx)
			// fmt.Print(", ")
			// fmt.Print(my)

			for _, row := range g.grid {
				for _, cell := range row {

					if cell != nil && cell.isOptional {
						invGeom := *cell.GeoM
						invGeom.Invert()

						lx, ly := invGeom.Apply(float64(x), float64(y))
						if lx >= 0 && lx < float64(cell.imgW) && ly > 0 && ly < float64(cell.imgH) {
							if interacted {
								if cell.isLegitCypher {
									cell.texRef = texturePacks["block"][4]
									g._levelScore += 1
									g._levelStreak += 1
									g.playerScore += g.level * g.level
									g.spawnSound("correct")
								} else {
									cell.texRef = texturePacks["block"][5]
									// g.playerScore -= 1
									if g._levelStreak == 0 {
										// I have done this just quickly to bring the
										// player down a level when createGrid() is being
										// constructed
										g._levelStreak = -1
									} else {
										g._levelStreak = 0
									}

									g.playerScore -= (g.level * g.level) / 2
									g.spawnSound("incorrect")
								}

								// Set to change level
								g.choiceMade = true
								g._timeCapture = g._timeElapsed

								break
							} else {
								// Hovering Over Optional cell
								cell.texRef = texturePacks["block"][3]
							}
						} else {
							// Not Hovering Over Optional Cell
							cell.texRef = texturePacks["block"][2]
						}
					}
				}
			}
		} else if g._timeElapsed-g._timeCapture > 1.5 {
			// After grace period (Add short grace period with win or loss sound effect)
			g.createGrid()
			g.choiceMade = false
		}
	}

	return nil
}

type shape string
type shapeType int

func ShapeDraw(g *Game, screen *ebiten.Image, gridPos [2]int, cell Cell) {
	// NOTE - ALWAYS SCALE BEFORE TRANSLATING

	//shapeSize := 75
	//CELLSCOUNT := 3 - 1 // Indexed
	// xcellSize := 1000
	// ycellSize := 1000
	// fmt.Println("screenH: " + strconv.Itoa(g.screenHeight))

	//xPadding := 750 // How much is left over divided by two for each side

	cellOp := &ebiten.DrawImageOptions{}
	// cellOp.GeoM.Scale(blockScale[0], blockScale[1])
	// cellOp.GeoM.Translate(x, y)

	// fmt.Println("padding: " + strconv.Itoa(xPadding) + " y: " + fmt.Sprintf("%f", y) + " GridPos[0]: " + strconv.Itoa(gridPos[0]))
	x := cell.GeoM.Element(0, 2)
	y := cell.GeoM.Element(1, 2)
	cellOp.GeoM = *cell.GeoM

	if cell.isShown {

		screen.DrawImage(g.textures[cell.texRef], cellOp)

		GEMSIZE := 512
		GEMOFFSET := []float64{95, 115}

		// Draw gems
		for index, gemID := range cell.cypher {
			gemOp := &ebiten.DrawImageOptions{}
			gemOp.GeoM.Translate(
				x+float64(index*(GEMSIZE+10))+GEMOFFSET[0],
				y+GEMOFFSET[1])
			screen.DrawImage(g.textures[texturePacks["gem"][gemID-1]], gemOp)

		}
	} else {

		screen.DrawImage(g.textures[cell.texRef], cellOp)

		FONTOFFSET := [2]float64{350.0, 75.0}

		textOp := &text.DrawOptions{}
		textOp.GeoM.Scale(15.5, 15.5) // ALWAYS SCALE FIRST
		textOp.GeoM.Translate(x+FONTOFFSET[0], y+FONTOFFSET[1])
		textOp.ColorScale.ScaleWithColor(color.Black)
		// Convert cypher list (list[int]) to string type
		strSlice := make([]string, len(cell.cypher))
		for idx, val := range cell.cypher {
			strSlice[idx] = strconv.Itoa(val)
		}

		text.Draw(
			screen,
			strings.Join(strSlice, "  "),
			g.fontFace,
			textOp)

	}

}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{220, 220, 220, 255})

	if g.gameState == "MENU" {
		textOp := &text.DrawOptions{}
		textOp.GeoM.Scale(15.5, 15.5) // ALWAYS SCALE FIRST
		textOp.GeoM.Translate(float64(g.screenWidth)/2-1300, float64(g.screenHeight)/2)
		textOp.ColorScale.ScaleWithColor(color.Black)
		// Game Score, Level, Stats, etc
		text.Draw(
			screen,
			"Click Anywhere To Play!",
			g.fontFace,
			textOp)
	}

	if g.gameState == "SCORE" {
		textOp := &text.DrawOptions{}
		textOp.GeoM.Scale(15.5, 15.5) // ALWAYS SCALE FIRST
		textOp.GeoM.Translate(float64(g.screenWidth)/2-800, float64(g.screenHeight)/2-400)
		textOp.ColorScale.ScaleWithColor(color.Black)
		// Game Score, Level, Stats, etc

		// Display Score Widget
		g.gameUI.Draw(screen)

		text.Draw(
			screen,
			fmt.Sprintf("You Scored %d!", g.playerScore),
			g.fontFace,
			textOp,
		)

	}

	if g.gameState == "PLAY" {
		textOp := &text.DrawOptions{}
		textOp.GeoM.Scale(15.5, 15.5) // ALWAYS SCALE FIRST
		textOp.GeoM.Translate(15, 15)
		textOp.ColorScale.ScaleWithColor(color.Black)
		// Game Score, Level, Stats, etc
		text.Draw(
			screen,
			"Score: "+strconv.Itoa(int(g.playerScore)),
			g.fontFace,
			textOp)

		timeTextOp := &text.DrawOptions{}
		timeTextOp.GeoM.Scale(15.5, 15.5) // ALWAYS SCALE FIRST
		timeTextOp.GeoM.Translate(15, 250.0)
		timeTextOp.ColorScale.ScaleWithColor(color.Black)
		text.Draw(screen,
			"Time: "+fmt.Sprintf("%.2fs", g._gameTime-g._timeElapsed),
			g.fontFace, timeTextOp)

		for rowIndex, row := range g.grid {
			//fmt.Printf("--- Starting Outer Row Index: %d (Columns: %d) ---\n", rowIndex, len(row))

			for colIndex, cell := range row {

				if cell != nil {
					ShapeDraw(g, screen, [2]int{rowIndex, colIndex}, *cell)
				}
			}
		}
	}

	g.debugui.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	g.scaleW = 25
	g.scaleH = 25
	g.screenWidth = 320 * g.scaleW
	g.screenHeight = 240 * g.scaleH
	return g.screenWidth, g.screenHeight
}

func (g *Game) Refresh() {
	g.playerScore = 0
	g.streak = 0
	g.level = 1
	g._levelStreak = 0
	g._levelScore = 0
	g._gameTime = 1 //60 * 5 // 60s * {x}mins
	g._timeElapsed = 0.0
	g._timeCapture = 0.0

	// CREATE GRID
	g.createGrid()
}

//go:embed assets/fonts/Calibre-0P3z.ttf
var ttf []byte

//go:embed assets/audio/correct.wav
var audioCorrect []byte

//go:embed assets/audio/incorrect.wav
var audioIncorrect []byte

var audioContext *audio.Context
var soundCorrectPlayer *audio.Player
var soundIncorrectPlayer *audio.Player

func (g *Game) Setup() error {

	// for {
	// 	// Await JS communicatio establishment
	// 	if gameLoaded == true {
	// 		break
	// 	}
	// }

	// Load Textures
	ASSETSROOT := "./shape_cypher/assets/texturepack/"
	g.textures = make(map[string]*ebiten.Image)
	texturePacks = make(map[string][]string)
	//g.texturePaths = make([]string)

	texturePacks["gem"] = []string{
		"gems/gem_emerald_green_outline.png",
		"gems/gem_triangle_purple_outline.png",
		"gems/gem_diamond_blue_outline.png",
		"gems/gem_octagon_red_outline.png",
	}
	texturePacks["block"] = []string{
		"blocks/block_2_black_outline.png",
		"blocks/block_2_white_outline.png",
		"blocks/paddle_normal.png",
		"blocks/paddle_normal_outline.png",
		"blocks/paddle_correct_outline.png",
		"blocks/paddle_incorrect_outline.png",
	}

	for _, texturePack := range texturePacks {
		for _, texturePath := range texturePack {
			fullTexturePath := ASSETSROOT + texturePath
			//texturePack[packName] = append(&texturePacks[packName], &texturePath)

			texture, _, err := ebitenutil.NewImageFromFile(fullTexturePath)
			if err != nil {
				log.Fatal(err)
			} else {
				g.textures[texturePath] = texture
			}
		}

	}
	fmt.Println("LOADED TEXTURES:")
	fmt.Println(g.textures)

	// Font
	src, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		log.Fatal(err)
	}
	g.textSrc = src
	g.fontFace = text.NewGoXFace(basicfont.Face7x13)

	fmt.Println("FONT LOADED")

	// Audio - Players gets loaded into g.soundPlayers
	audioContext = audio.NewContext(44100)
	g.loadAudio("correct", audioCorrect)
	g.loadAudio("incorrect", audioIncorrect)

	fmt.Println("AUDIO LOADED")

	// Game Variables
	g.Refresh()

	// Widgets
	g.gameUI = &furex.View{
		Width:      8000,
		Height:     6000,
		AlignItems: furex.AlignItemCenter,
		Justify:    furex.JustifyCenter,
		Direction:  furex.Column,
	}

	g.gameUI.AddChild(&furex.View{
		Width:        750,
		Height:       300,
		MarginBottom: 1500,
		Handler:      g.returnBtn,
	})
	g.gameUI.AddChild(&furex.View{
		Width:        2000,
		Height:       300,
		MarginBottom: 100,
		Handler:      g.nameEntry,
	})
	g.gameUI.AddChild(&furex.View{
		Width:   750,
		Height:  300,
		Handler: g.shareBtn,
	})

	// Little Message
	fmt.Println("No cheating! Have fun :)\n-Patrick")

	return nil
}

func (g *Game) loadAudio(name string, fileBytes []byte) {
	stream, err := wav.DecodeWithoutResampling(bytes.NewBuffer(fileBytes))
	if err != nil {
		log.Fatal()
	}

	decodedBytes, err := io.ReadAll(stream) // := audio.NewInfiniteLoop(stream, stream.Length())
	if err != nil {
		log.Fatal()
	}

	// Loads the sound-players into map for easy use
	g.soundPlayers[name] = decodedBytes
}

func (g *Game) createGrid() {
	// CREATE GRID
	g.grid = make([][]*Cell, 0)
	// Not sure if Go has a garbage collector - may need to delete previous g.grid data

	// Level Specific Setup //
	var SHUFFLEROWS int
	var OPTIONALROWS []int
	var CYPTHERROWS []int

	// Set level according to current score and streak
	if (g._levelScore >= 3 && g._levelStreak > 2) || (g._levelScore > 3) {
		g.level += 1
		g._levelScore = 0
		g._levelStreak = 0

	} else if g._levelStreak < 0 {
		if g.level != 1 {
			g.level -= 1
			g.playerScore -= 1
		}
	}

	//g.playerScore = g.level

	// Define parameters according to level
	switch g.level {
	case 1: // If want to score by level instead 1,2,3,4,5:
		SHUFFLEROWS = 1
		OPTIONALROWS = []int{1}
		CYPTHERROWS = []int{}

	case 2:
		SHUFFLEROWS = 2
		if rand.IntN(2) == 1 {
			// Optional row then cypher row
			OPTIONALROWS = []int{1}
			CYPTHERROWS = []int{2}
		} else {
			// cypher row then optional row
			CYPTHERROWS = []int{1}
			OPTIONALROWS = []int{2}
		}

	case 3, 4:
		SHUFFLEROWS = 3
		OPTIONALROWS = []int{2}
		CYPTHERROWS = []int{1, 3}

	default:
		SHUFFLEROWS = 4
		if rand.IntN(2) == 1 {
			OPTIONALROWS = []int{2}
			CYPTHERROWS = []int{1, 3, 4}
		} else {
			OPTIONALROWS = []int{3}
			CYPTHERROWS = []int{1, 2, 4}
		}
	}

	//////////////////////////

	newShuffle := []int{1, 2, 3, 4}

	// First cell
	g.grid = append(g.grid, []*Cell{
		nil,
		newCell(0, [2]int{0, 1}, true, newShuffle),
		nil,
	})

	var newSequence []int
	var prevSequence []int

	newSequence = newShuffle

	// Shuffled Rows
	for row := 1; row < SHUFFLEROWS+1; row++ {
		newShuffle = getRandomSequence(1, 4)
		prevSequence = newSequence
		newSequence = []int{
			prevSequence[newShuffle[0]-1],
			prevSequence[newShuffle[1]-1],
			prevSequence[newShuffle[2]-1],
			prevSequence[newShuffle[3]-1],
		}

		if slices.Contains(OPTIONALROWS, row) {
			// This row has multiple sequences to display

			optionalCells := []*Cell{
				newCell(2, [2]int{row, 0}, false, getRandomSequence(1, 4)),
				newCell(2, [2]int{row, 1}, false, getRandomSequence(1, 4)),
				newCell(2, [2]int{row, 2}, false, getRandomSequence(1, 4)),
			}

			// Select 1 option randomly to be the legit shuffle
			trueShuffle := rand.IntN(3)
			optionalCells[trueShuffle].isLegitCypher = true
			optionalCells[trueShuffle].cypher = newShuffle

			// For Debugging
			// fmt.Print("Debug Guide: ")
			// fmt.Println(optionalCells[trueShuffle].cypher)

			// Enforce Prevention of Sequence Duplicates
			for cellIdx, cell := range optionalCells {
				for otherCellIdx, otherCell := range optionalCells {
					if cellIdx != otherCellIdx && cellIdx != trueShuffle {
						// Make sure not comparing against its own sequence AND make sure not reshuffling the true shuffle
						if slices.Equal(cell.cypher, otherCell.cypher) {
							randomIdxToSwap1 := rand.IntN(2) + 2
							randomIdxToSwap2 := rand.IntN(2)

							// Swap Indices
							// fmt.Print("Before: "); fmt.Println(cell.cypher)
							temp := cell.cypher[randomIdxToSwap2]

							cell.cypher[randomIdxToSwap2] = cell.cypher[randomIdxToSwap1]
							cell.cypher[randomIdxToSwap1] = temp
							// fmt.Print("after: "); fmt.Println(cell.cypher)

							// fmt.Println("HAD TO CHANGE A DUPLICATE")
						}

					}
				}

			}

			g.grid = append(g.grid, []*Cell{
				optionalCells[0],
				optionalCells[1],
				optionalCells[2],
			})

		} else if slices.Contains(CYPTHERROWS, row) {

			g.grid = append(g.grid, []*Cell{
				nil,
				newCell(1, [2]int{row, 1}, true, []int(newShuffle)),
				nil,
			})
		}
	}

	// Last Row
	g.grid = append(g.grid, []*Cell{
		nil,
		newCell(0, [2]int{SHUFFLEROWS + 1, 1}, true, newSequence),
		nil,
	})

}

func getRandomSequence(minNum int, maxNum int) []int {
	seq := rand.Perm(maxNum)
	for idx := range seq {
		seq[idx] += minNum
	}
	return seq
}

// "SendCookiesToGame"
func loadCookieData(this js.Value, args []js.Value) any {
	savedPlayerName := args[0].String()

	if savedPlayerName != "" {
		// gameInstance.nameEntry.InputText = playerName
		gameInstance.nameEntry.InputText = savedPlayerName
		fmt.Println(fmt.Sprintf("Playing as %s", savedPlayerName))
	} else {
		// gameInstance.nameEntry.InputText = "Guest"
		fmt.Println("Playing as Guest")
	}

	return nil
}

// "RecvScoreFromGame"
func sendDataToJS(this js.Value, args []js.Value) any {
	data, exists := jsOutQueue.dequeue()
	if exists {

		bytes, err := json.Marshal(data)
		if err != nil {
			log.Fatal(err.Error())
		}
		return js.ValueOf(string(bytes))
	}
	return nil
}

func informJSGameStart(this js.Value, args []js.Value) any {
	return true
}

func beginGame(this js.Value, args []js.Value) any {
	fmt.Println("Game Start")
	gameLoaded = true
	return true
}

func main() {
	// js connection
	js.Global().Set("RecvScoreFromGame", js.FuncOf(sendDataToJS))
	js.Global().Set("SendCookiesToGame", js.FuncOf(loadCookieData))

	js.Global().Set("CheckGameStart", js.FuncOf(informJSGameStart))
	js.Global().Set("AckGameStart", js.FuncOf(beginGame))

	fmt.Println("Loaded js functions")
	js.Global().Call("onGameReady", "Binary Loaded")

	// await JS acknowledgement of gamestart

	ebiten.SetWindowTitle("Shape Cypher")

	fmt.Println("Start game")
	gameInstance = NewGame()

	if err := ebiten.RunGame(gameInstance); err != nil {
		log.Fatal(err)
	}
}
