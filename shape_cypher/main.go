package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"
	"log"
	"strconv"
	"strings"

	shapes "github.com/erparts/go-shapes"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
)

const ()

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
	cypher [4]int

	cellDrawOp *ebiten.DrawImageOptions
	isShown    bool

	isOptional    bool
	isLegitCypher bool
}

type Game struct {
	// Not Used
	renderer *shapes.Renderer

	// Font
	fontFace text.Face
	debugui  debugui.DebugUI
	textSrc  *text.GoTextFaceSource

	// Screen
	screenWidth  int
	screenHeight int

	// Textures
	textures map[string]*ebiten.Image
	// Category: [texture1, tex2, ...]
	texturePacks map[string][]string

	show                 bool
	ORIGINAL_SHAPE_CODES [4]int

	// Each cell should contain an ID of what Sequence is in it (if showShapes, is IO and must draw shapes else, show new indices)
	grid    [][]*Cell
	cyphers [1]Sequence

	DEBUGMSG string
}

func NewGame() *Game {
	// Instantiate
	game := &Game{
		grid:     make([][]*Cell, 0),
		renderer: shapes.NewRenderer(),
	}
	// Call Initial Setup
	game.Setup()

	return game
}

func isOverlapping() {

}

func (g *Game) Update() error {

	if ebiten.IsMouseButtonPressed(ebiten.MouseButton0) {
		g.show = true
	} else {
		g.show = false
	}

	// TODO: Make Cells Interactive
	// for _, row := range g.grid {
	// 	for _, cell := range row {
	// 		if
	// 	}
	// }
	//g.debugui.Update()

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

	GEMSIZE := 512
	GEMOFFSET := []float64{95, 115}

	GAMEOFFSET := [2]float64{25.0, 25.0}

	cellOp := &ebiten.DrawImageOptions{}
	// cellOp.GeoM.Scale(blockScale[0], blockScale[1])
	// cellOp.GeoM.Translate(x, y)

	// fmt.Println("padding: " + strconv.Itoa(xPadding) + " y: " + fmt.Sprintf("%f", y) + " GridPos[0]: " + strconv.Itoa(gridPos[0]))

	if cell.isShown {

		blockScale := []float64{2.25, 1.5}
		BLOCKSIZE := []float64{1024 * blockScale[0], 1024 * blockScale[1]}

		x := GAMEOFFSET[0] + float64(BLOCKSIZE[0]*float64(gridPos[1]))
		y := GAMEOFFSET[1] + float64(BLOCKSIZE[1]*float64(gridPos[0]))

		// For the first and last cells - Shows initial & ultimate shape positioning
		cellOp.GeoM.Scale(blockScale[0], blockScale[1])
		cellOp.GeoM.Translate(x, y)
		screen.DrawImage(g.textures[g.texturePacks["block"][1]], cellOp)

		// Draw Gems
		for index, gemID := range cell.cypher {
			gemOp := &ebiten.DrawImageOptions{}
			gemOp.GeoM.Translate(
				x+float64(index*(GEMSIZE+10))+GEMOFFSET[0],
				y+GEMOFFSET[1])
			screen.DrawImage(g.textures[g.texturePacks["gem"][gemID-1]], gemOp)

		}
	} else {

		cytherBlockScale := []float64{1.75, 1.5}
		CYTHERBLOCKSIZE := []float64{1024 * cytherBlockScale[0], 1024 * cytherBlockScale[1]}
		cytherBlockSpacing := 700.0

		x := GAMEOFFSET[0] + float64(CYTHERBLOCKSIZE[0]*float64(gridPos[1])) + cytherBlockSpacing
		y := GAMEOFFSET[1] + float64(CYTHERBLOCKSIZE[1]*float64(gridPos[0]))

		// Draw cell around/behind text
		cellOp.GeoM.Scale(cytherBlockScale[0], cytherBlockScale[1])
		cellOp.GeoM.Translate(x, y)
		screen.DrawImage(g.textures[g.texturePacks["block"][2]], cellOp)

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
			strings.Join(strSlice, " "),
			g.fontFace,
			textOp)

	}

}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{220, 220, 220, 255})

	for rowIndex, row := range g.grid {
		//fmt.Printf("--- Starting Outer Row Index: %d (Columns: %d) ---\n", rowIndex, len(row))

		for colIndex, cell := range row {

			if cell != nil {
				ShapeDraw(g, screen, [2]int{rowIndex, colIndex}, *cell)
			}
		}
	}

	g.debugui.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	g.screenWidth = 320 * 25
	g.screenHeight = 240 * 25
	return g.screenWidth, g.screenHeight
}

func (g *Game) Setup() error {
	// Index Range (0, 1, ...)
	ROWS := 3
	OPTIONALROWS := 1
	//CYPHERED_ROWS := [2]int{1, 3}  then shows rows will be 0 & 4, optional row will be 2

	//g.grid = make([][]*Cell, ROWS)

	for row := 0; row < ROWS; row++ {
		if row == OPTIONALROWS {
			// This row has multiple sequences to display
			// Need to have two random, one legit

			rowCyphers := [3]Cell{
				{cypher: [4]int{1, 2, 3, 4}, isOptional: true, isLegitCypher: true},
				{cypher: [4]int{4, 4, 4, 4}, isOptional: true, isLegitCypher: false},
				{cypher: [4]int{4, 4, 4, 4}, isOptional: true, isLegitCypher: false},
			}
			optionsShuffle := [3]int{2, 0, 1} // Needs to be random array, same as shape cyphersfor non legit cyphers above

			g.grid = append(g.grid, []*Cell{
				&rowCyphers[optionsShuffle[0]],
				&rowCyphers[optionsShuffle[1]],
				&rowCyphers[optionsShuffle[2]],
			})

		} else {

			rowCypher := Cell{cypher: [4]int{1, 2, 3, 4}, isShown: true, isOptional: true, isLegitCypher: true}
			g.grid = append(g.grid, []*Cell{
				nil,
				&rowCypher,
				nil,
			})
		}
	}

	fmt.Println("GRID DATA:")
	fmt.Println(g.grid)

	// for rowIndex, rowArr := range g.grid {
	// 	for _, item := range rowArr {
	// 		fmt.Println(item)
	// 	}

	// 	g.DEBUGMSG += string(rowIndex)
	// }

	// Load Textures
	ASSETSROOT := "./shape_cypher/Assets/PuzzleGamesGraphicsPack/"
	g.textures = make(map[string]*ebiten.Image)
	g.texturePacks = make(map[string][]string)
	//g.texturePaths = make([]string)

	texturePacks := map[string][]string{}

	texturePacks["gem"] = []string{
		"Gems/gem_emerald_green_outline.png",
		"Gems/gem_triangle_purple_outline.png",
		"Gems/gem_diamond_blue_outline.png",
		"Gems/gem_octagon_red_outline.png",
	}
	texturePacks["block"] = []string{
		"Blocks/block_2_black_outline.png",
		"Blocks/block_2_white_outline.png",
		"Blocks/paddle_normal.png",
		"Blocks/paddle_normal_outline.png",
	}

	for packName, texturePack := range texturePacks {
		for _, texturePath := range texturePack {
			texturePath := ASSETSROOT + texturePath
			g.texturePacks[packName] = append(g.texturePacks[packName], texturePath)
			texture, _, err := ebitenutil.NewImageFromFile(texturePath)

			if err != nil {
				log.Fatal(err)
			} else {
				g.textures[texturePath] = texture
			}
		}

	}
	fmt.Println("LOADED TEXTURES:")
	fmt.Println(g.texturePacks)

	// Font

	src, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		log.Fatal(err)
	}
	g.textSrc = src
	g.fontFace = text.NewGoXFace(basicfont.Face7x13)

	fmt.Println("FONT LOADED")

	return nil
}

//go:embed Assets/Fonts/Calibre-0P3z.ttf
var ttf []byte

func main() {
	ebiten.SetWindowTitle("Shape Cypher")

	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
