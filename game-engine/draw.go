package main

import (
	_ "embed"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

const (
	TextHeight       = PortraitSize * 0.35
	uiStrokeWidth    = float32(2.0)
	PortraitSize     = 80
	ResourceBarSize  = 32
	ResourceIconSize = TextHeight
	BarHeight        = ResourceIconSize
	ActionSize       = (ScreenWidth - PortraitSize) / 3
)

//go:embed assets/pixeldroidConsoleRegular.ttf
var fontBytes []byte

var (
	GridColor     = color.RGBA{R: 170, G: 170, B: 170, A: 255}
	PlayerUIColor = color.RGBA{R: 0, G: 255, B: 0, A: 255}
	EnemyUIColor  = color.RGBA{R: 255, G: 0, B: 0, A: 255}
	TextColor     = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	HealthColor   = color.RGBA{R: 255, G: 100, B: 100, A: 255}
	ResourceColor = color.RGBA{R: 100, G: 100, B: 255, A: 255}

	UIFontFace font.Face
)

func init() {
	tt, err := opentype.Parse(fontBytes)
	if err != nil {
		log.Fatalf("Failed to parse embedded font: %v", err)
	}

	const dpi = 72
	UIFontFace, err = opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    TextHeight,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatalf("Failed to create font face: %v", err)
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.drawBackground(screen)
	g.drawGrid(screen)

	g.drawUnits(screen)
	g.drawUI(screen)

	// Debug / Status Info
	// ebitenutil.DebugPrint(screen, fmt.Sprintf("NEWTYPE 2D ENGINE (GO WASM)\nTurn: %d | Status: %s", g.turnNumber, g.statusMsg))
}

func (g *Game) drawBackground(screen *ebiten.Image) {
	// Background
	screen.Fill(color.RGBA{R: 18, G: 24, B: 38, A: 255})
}

func calcGridSize() (float32, float32, float32, float32, float32) {
	// Calculating how big the hexagons should be
	// Hexs overlap width wise which is what the magic numbers are for
	hexWidth := float32(ScreenWidth) / (GridWidth*0.75 + 0.25)
	hexHeight := float32(ScreenHeight) / GridHeight

	hexRadius := min(hexHeight, hexWidth) / 2.0
	gridScreenHeight := (GridHeight + 0.5) * hexRadius * 2.0
	gridScreenWidth := (GridWidth*0.75 + 0.25) * hexRadius * 2.0
	yOffset := (ScreenHeight - gridScreenHeight) / 2.0
	xOffset := (ScreenWidth - gridScreenWidth) / 2.0
	return hexRadius, gridScreenHeight, gridScreenWidth, yOffset, xOffset
}

func (g *Game) drawGrid(screen *ebiten.Image) {

	drawHexagon := func(screen *ebiten.Image, x, y, r, strokeWidth float32) {
		vertices := [6][2]float32{
			{x - r, y},
			{x - r/2.0, y - r},
			{x + r/2.0, y - r},
			{x + r, y},
			{x + r/2.0, y + r},
			{x - r/2.0, y + r},
		}
		for index := range vertices {
			vertexA := vertices[index]
			vertexB := vertices[(index+1)%6]
			vector.StrokeLine(screen, vertexA[0], vertexA[1], vertexB[0], vertexB[1], strokeWidth, GridColor, false)
		}
	}

	hexRadius, _, _, yOffset, xOffset := calcGridSize()

	for column := range g.grid {
		xPos := xOffset + float32(column)*1.5*hexRadius + hexRadius
		for cell := range g.grid[column] {
			// Need to offset the hexagons height a bit
			yPos := yOffset + float32(cell*2)*hexRadius + hexRadius*float32(column%2+1)
			drawHexagon(screen, xPos, yPos, hexRadius, 2.0)
		}
	}
}

func (g *Game) drawUnits(screen *ebiten.Image) {
	for _, unit := range g.player.units {
		vector.DrawFilledCircle(screen, unit.X, unit.Y, 20.0, unit.Color, true)
	}
}

// TODO: Next function to write up, need to draw rectangles for UI and section it for player name, commander, resource count, and possible actions
func (g *Game) drawUI(screen *ebiten.Image) {
	// Calculate empty space for header / footer UI
	ySpace := float32(PortraitSize)

	// Draw border above and below game grid
	vector.StrokeLine(screen, 0, ySpace, ScreenWidth, ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, 0, ScreenHeight-ySpace, ScreenWidth, ScreenHeight-ySpace, uiStrokeWidth, PlayerUIColor, false)

	// TURN NUMBER
	text.Draw(screen, g.turnNumberString, UIFontFace, 16, int(ySpace+16), TextColor)

	g.drawPortraits(screen, ySpace)
	g.drawHealthBars(screen, ySpace)
	g.drawResourceBars(screen, ySpace)
	g.drawActions(screen, ySpace)
}

func (g *Game) drawPortraits(screen *ebiten.Image, ySpace float32) {
	// PORTRAIT
	vector.StrokeLine(screen, PortraitSize, 0, PortraitSize, ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize, ScreenHeight-ySpace, PortraitSize, ScreenHeight, uiStrokeWidth, PlayerUIColor, false)
	text.Draw(screen, "COM\nPORTRAIT", UIFontFace, 0, TextHeight*0.75, TextColor)
	text.Draw(screen, "COM\nPORTRAIT", UIFontFace, 0, int(ScreenHeight-ySpace+TextHeight*0.75), TextColor)
	// TODO: Read portraits from file and actually display
	// get commander name and then display corresponding image
}

func (g *Game) drawHealthBars(screen *ebiten.Image, ySpace float32) {
	// HEALTH BARS
	// separators for health / resource bars
	var spaceForHealthBar float32 = ScreenWidth - PortraitSize - ResourceBarSize - ResourceIconSize
	startOfHealthBar := float32(PortraitSize)
	var healthBarSizePlayer float32 = spaceForHealthBar * (float32(g.player.health) / MaxHealth)
	var healthBarSizeEnemy float32 = spaceForHealthBar * (float32(g.enemy.health) / MaxHealth)

	vector.DrawFilledRect(screen, startOfHealthBar, ScreenTop, healthBarSizeEnemy, BarHeight, HealthColor, false)
	vector.DrawFilledRect(screen, startOfHealthBar, ScreenBottom-ySpace, healthBarSizePlayer, BarHeight, HealthColor, false)
	vector.StrokeLine(screen, PortraitSize, ResourceIconSize, ScreenWidth, ResourceIconSize, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize, ScreenHeight-ySpace+ResourceIconSize, ScreenWidth, ScreenHeight-ySpace+ResourceIconSize, uiStrokeWidth, PlayerUIColor, false)
	text.Draw(screen, g.enemy.healthString, UIFontFace, PortraitSize+5, TextHeight*0.75, TextColor)
	text.Draw(screen, g.player.healthString, UIFontFace, PortraitSize+5, int(ScreenHeight-ySpace+TextHeight*0.75), TextColor)
}

func (g *Game) drawResourceBars(screen *ebiten.Image, ySpace float32) {
	spaceForHealthBar := float32(ScreenWidth - PortraitSize - ResourceBarSize - ResourceIconSize)
	startOfResourceBar := float32(PortraitSize) + spaceForHealthBar
	// RES BARS
	vector.StrokeLine(screen, startOfResourceBar, 0, startOfResourceBar, TextHeight, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, startOfResourceBar, ScreenHeight-ySpace+(TextHeight), startOfResourceBar, ScreenHeight-ySpace, uiStrokeWidth, PlayerUIColor, false)
	text.Draw(screen, g.enemy.resourceString, UIFontFace, int(startOfResourceBar), TextHeight*0.75, TextColor)
	text.Draw(screen, g.enemy.resourceString, UIFontFace, int(startOfResourceBar), int(ScreenHeight-ySpace+TextHeight*0.75), TextColor)
}

func (g *Game) drawActions(screen *ebiten.Image, ySpace float32) {
	// POSSIBLE ACTIONS
	vector.StrokeLine(screen, PortraitSize+ActionSize, TextHeight, PortraitSize+ActionSize, ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize+(2*ActionSize), TextHeight, PortraitSize+(2*ActionSize), ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize+ActionSize, ScreenHeight-ySpace+TextHeight, PortraitSize+ActionSize, ScreenHeight, uiStrokeWidth, PlayerUIColor, false)
	vector.StrokeLine(screen, PortraitSize+(2*ActionSize), ScreenHeight-ySpace+TextHeight, PortraitSize+(2*ActionSize), ScreenHeight, uiStrokeWidth, PlayerUIColor, false)

	text.Draw(screen, "Spawn\nA", UIFontFace, PortraitSize, TextHeight*01.75, TextColor)
	text.Draw(screen, "Spawn\nA", UIFontFace, PortraitSize, int(ScreenHeight-ySpace+TextHeight*1.75), TextColor)
	text.Draw(screen, "Lay\nMine", UIFontFace, PortraitSize+ActionSize, TextHeight*1.75, TextColor)
	text.Draw(screen, "Lay\nMine", UIFontFace, PortraitSize+ActionSize, int(ScreenHeight-ySpace+TextHeight*1.75), TextColor)
	text.Draw(screen, "Spawn\nB", UIFontFace, PortraitSize+2*ActionSize, TextHeight*1.75, TextColor)
	text.Draw(screen, "Spawn\nB", UIFontFace, PortraitSize+2*ActionSize, int(ScreenHeight-ySpace+TextHeight*1.75), TextColor)
}
