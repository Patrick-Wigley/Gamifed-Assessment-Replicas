package main

import (
	"fmt"
	"image/color"
	"log"

	shapes "github.com/erparts/go-shapes"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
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
	ID     int
	cypher [4]int

	isOptional    bool
	isLegitCypher bool
}

type Game struct {
	// Not Used
	renderer *shapes.Renderer

	// Screen
	screenWidth  int
	screenHeight int

	// Textures
	textures     map[string]*ebiten.Image
	texturePaths []string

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

	return nil
}

type shape string
type shapeType int

func ShapeDraw(g *Game, shapeID int, screen *ebiten.Image, gridPos [2]int) {
	//shapeSize := 75
	//CELLSCOUNT := 3 - 1 // Indexed
	xCellSize := 1000

	// fmt.Println("screenH: " + strconv.Itoa(g.screenHeight))

	xPadding := 750 // How much is left over divided by two for each side

	x := float64(xPadding + (xCellSize * gridPos[1]))
	y := float64(100 * gridPos[0])
	// fmt.Println("padding: " + strconv.Itoa(xPadding) + " y: " + fmt.Sprintf("%f", y) + " GridPos[0]: " + strconv.Itoa(gridPos[0]))

	size := 0.075
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	op.GeoM.Scale(size, size)

	screen.DrawImage(g.textures[g.texturePaths[shapeID]], op)

}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{220, 220, 220, 255})

	for rowIndex, row := range g.grid {
		fmt.Printf("--- Starting Outer Row Index: %d (Columns: %d) ---\n", rowIndex, len(row))

		for colIndex, col := range row {

			if col != nil {
				ShapeDraw(g, colIndex, screen, [2]int{rowIndex, colIndex})
			}
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	g.screenWidth = 320
	g.screenHeight = 240
	return 320, 240
}

func (g *Game) Setup() error {
	fmt.Println("test")
	g.DEBUGMSG = "Grid: "

	// Index Range (0, 1, ...)
	ROWS := 3
	OPTIONAL_ROWS := 1

	g.grid = make([][]*Cell, ROWS*3)

	for row := 0; row < ROWS; row++ {
		if row == OPTIONAL_ROWS {
			// This row has multiple sequences to display
			// Need to have two random, one legit

			rowCyphers := [3]Cell{
				{cypher: [4]int{1, 2, 3, 4}, isOptional: true, isLegitCypher: true},
				{cypher: [4]int{4, 4, 4, 4}, isOptional: true, isLegitCypher: false},
				{cypher: [4]int{4, 4, 4, 4}, isOptional: true, isLegitCypher: false},
			}
			optionsShuffle := [3]int{0, 2, 1} // Needs to be random array, same as shape cyphersfor non legit cyphers above

			g.grid = append(g.grid, []*Cell{
				&rowCyphers[optionsShuffle[0]],
				&rowCyphers[optionsShuffle[1]],
				&rowCyphers[optionsShuffle[2]],
			})

		} else {

			rowCypher := Cell{cypher: [4]int{1, 2, 3, 4}, isOptional: true, isLegitCypher: true}
			g.grid = append(g.grid, []*Cell{
				nil,
				&rowCypher,
				nil,
			})
		}
	}

	for rowIndex, rowArr := range g.grid {
		for _, item := range rowArr {
			fmt.Println(item)
		}

		g.DEBUGMSG += string(rowIndex)
	}

	// Load Textures
	ASSETSROOT := "./shape_cypher/Assets/PuzzleGamesGraphicsPack/"
	g.textures = make(map[string]*ebiten.Image)
	//g.texturePaths = make([]string)

	texturePaths := []string{
		"Gems/gem_emerald_green_outline.png",
		"Gems/gem_triangle_purple_outline.png",
		"Gems/gem_diamond_blue_outline.png",
		"Gems/gem_octagon_red_outline.png",
	}

	for _, texturePath := range texturePaths {
		texturePath := ASSETSROOT + texturePath
		fmt.Println("LOADING TEXTURE: " + texturePath)
		g.texturePaths = append(g.texturePaths, texturePath)
		texture, _, err := ebitenutil.NewImageFromFile(texturePath)

		if err != nil {
			log.Fatal(err)
		} else {
			g.textures[texturePath] = texture
		}
	}

	return nil
}

func main() {
	ebiten.SetWindowTitle("Shape Cypher")

	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
