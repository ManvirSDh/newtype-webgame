package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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

//go:embed assets/terminus24.png
var fontAtlasBytes []byte

//go:embed assets/terminus12.png
var smallFontAtlasBytes []byte

const (
	firstGlyph = 32
	lastGlyph  = 126
)

// pixelFont is a Terminus Bold bitmap strike baked by assets/gen_terminus_atlas.py.
type pixelFont struct {
	w, h, ascent int
	glyphs       [lastGlyph - firstGlyph + 1]*ebiten.Image
}

var (
	uiFont    = &pixelFont{w: 12, h: 24, ascent: 20}
	smallFont = &pixelFont{w: 6, h: 12, ascent: 10}
)

func (f *pixelFont) load(data []byte) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatalf("Failed to decode font atlas: %v", err)
	}
	atlas := ebiten.NewImageFromImage(img)
	for i := range f.glyphs {
		f.glyphs[i] = atlas.SubImage(image.Rect(i*f.w, 0, (i+1)*f.w, f.h)).(*ebiten.Image)
	}
}

//go:embed assets/commander_icon.png
var commanderIconBytes []byte

var commanderIcons = map[string]*ebiten.Image{}

var (
	GridColor     = color.RGBA{R: 170, G: 170, B: 170, A: 255}
	PlayerUIColor = color.RGBA{R: 0, G: 255, B: 0, A: 255}
	EnemyUIColor  = color.RGBA{R: 255, G: 0, B: 0, A: 255}
	TextColor     = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	HealthColor   = color.RGBA{R: 255, G: 100, B: 100, A: 255}
	ResourceColor = color.RGBA{R: 100, G: 100, B: 255, A: 255}

	DamagePopupRed    = color.RGBA{R: 255, G: 50, B: 50, A: 255}
	DamagePopupYellow = color.RGBA{R: 255, G: 220, B: 0, A: 255}
)

func init() {
	uiFont.load(fontAtlasBytes)
	smallFont.load(smallFontAtlasBytes)

	iconImg, _, err := image.Decode(bytes.NewReader(commanderIconBytes))
	if err != nil {
		log.Fatalf("Failed to decode commander icon: %v", err)
	}
	icon := ebiten.NewImageFromImage(iconImg)
	for _, name := range Commanders {
		commanderIcons[name] = icon
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.state == StateCommanderSelect {
		g.drawBackground(screen)
		g.drawCommanderSelect(screen)
		return
	}
	g.drawBackground(screen)
	g.drawMineZones(screen)
	g.drawGrid(screen)

	g.drawUnits(screen)
	g.drawParticles(screen)
	g.drawDamagePopups(screen, false)
	g.drawDirectionArrows(screen)
	g.drawUI(screen)
	g.drawDamagePopups(screen, true)
	if g.state == StateGameOver {
		g.drawGameOver(screen)
	}
}

func (g *Game) drawBackground(screen *ebiten.Image) {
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

func hexCenter(column, row int) (float32, float32) {
	hexRadius, _, _, yOffset, xOffset := calcGridSize()
	x := xOffset + float32(column)*1.5*hexRadius + hexRadius
	y := yOffset + float32(row*2)*hexRadius + hexRadius*float32(column%2+1)
	return x, y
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

var ArrowColor = color.RGBA{R: 255, G: 255, B: 0, A: 255}

func (g *Game) drawDirectionArrows(screen *ebiten.Image) {
	if g.selected == nil {
		return
	}
	hexRadius, _, _, _, _ := calcGridSize()
	for d := DirUp; d <= DirUpLeft; d++ {
		tx, ty, hx, hy := arrowEndpoints(g.selected, d, hexRadius)
		vector.StrokeLine(screen, tx, ty, hx, hy, uiStrokeWidth, ArrowColor, true)
		angle := math.Atan2(float64(hy-ty), float64(hx-tx))
		for _, side := range []float64{-0.5, 0.5} {
			bx := hx - float32(math.Cos(angle+side))*hexRadius*0.35
			by := hy - float32(math.Sin(angle+side))*hexRadius*0.35
			vector.StrokeLine(screen, hx, hy, bx, by, uiStrokeWidth, ArrowColor, true)
		}
	}
}

func (g *Game) drawUnits(screen *ebiten.Image) {
	hexRadius, _, _, _, _ := calcGridSize()
	for _, p := range []*Player{&g.enemy, &g.player} {
		ring := PlayerUIColor
		if p == &g.enemy {
			ring = EnemyUIColor
		}
		for _, unit := range p.units {
			vector.DrawFilledCircle(screen, unit.X, unit.Y, hexRadius*0.6, unit.Color, true)
			vector.StrokeCircle(screen, unit.X, unit.Y, hexRadius*0.6, uiStrokeWidth, ring, true)
			if g.selected != unit {
				drawDirectionTriangle(screen, unit, hexRadius)
			}
			drawUnitHealthBar(screen, unit, hexRadius)
		}
	}
}

var (
	dirMarkerColor = ArrowColor
	whitePixel     = newWhitePixel()
)

func newWhitePixel() *ebiten.Image {
	img := ebiten.NewImage(1, 1)
	img.Fill(color.White)
	return img
}

func drawUnitHealthBar(screen *ebiten.Image, u *Unit, hexRadius float32) {
	if u.MaxHealth <= 0 {
		return
	}
	w, h := hexRadius*1.2, float32(3)
	x, y := u.X-w/2, u.Y+hexRadius*0.7
	frac := float32(u.Health) / float32(u.MaxHealth)
	frac = max(0, min(1, frac))
	vector.DrawFilledRect(screen, x, y, w, h, color.RGBA{R: 60, G: 0, B: 0, A: 255}, false)
	vector.DrawFilledRect(screen, x, y, w*frac, h, HealthColor, false)
}

var (
	mineLaidColor    = color.RGBA{R: 255, G: 0, B: 0, A: 70}
	minePreviewColor = color.RGBA{R: 255, G: 0, B: 0, A: 30}
)

func fillHex(screen *ebiten.Image, x, y, r float32, c color.RGBA) {
	a := float32(c.A) / 255
	vert := func(px, py float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: px, DstY: py, ColorR: float32(c.R) / 255 * a, ColorG: float32(c.G) / 255 * a, ColorB: float32(c.B) / 255 * a, ColorA: a}
	}
	vs := []ebiten.Vertex{
		vert(x, y),
		vert(x-r, y), vert(x-r/2, y-r), vert(x+r/2, y-r), vert(x+r, y), vert(x+r/2, y+r), vert(x-r/2, y+r),
	}
	idx := []uint16{0, 1, 2, 0, 2, 3, 0, 3, 4, 0, 4, 5, 0, 5, 6, 0, 6, 1}
	screen.DrawTriangles(vs, idx, whitePixel, nil)
}

func (g *Game) drawMineZones(screen *ebiten.Image) {
	hexRadius, _, _, _, _ := calcGridSize()
	for _, m := range g.mines {
		for _, c := range m.Cells {
			x, y := hexCenter(c[0], c[1])
			fillHex(screen, x, y, hexRadius, mineLaidColor)
		}
	}
	if g.placingMine {
		cx, cy := ebiten.CursorPosition()
		if col, row, ok := cellAtPoint(cx, cy); ok {
			for _, c := range mineCells(col, row) {
				x, y := hexCenter(c[0], c[1])
				fillHex(screen, x, y, hexRadius, minePreviewColor)
			}
		}
	}
}

func drawDirectionTriangle(screen *ebiten.Image, u *Unit, hexRadius float32) {
	v := dirVectors[u.MoveDirection]
	l := math.Hypot(v[0], v[1])
	dx, dy := float32(v[0]/l), float32(v[1]/l)
	px, py := -dy, dx
	tip := hexRadius * 0.35
	back := hexRadius * 0.15
	half := hexRadius * 0.15
	pts := [3][2]float32{
		{u.X + dx*tip, u.Y + dy*tip},
		{u.X - dx*back + px*half, u.Y - dy*back + py*half},
		{u.X - dx*back - px*half, u.Y - dy*back - py*half},
	}
	cr, cg, cb, ca := dirMarkerColor.RGBA()
	var vs [3]ebiten.Vertex
	for i, p := range pts {
		vs[i] = ebiten.Vertex{
			DstX: p[0], DstY: p[1], SrcX: 0, SrcY: 0,
			ColorR: float32(cr) / 0xffff, ColorG: float32(cg) / 0xffff, ColorB: float32(cb) / 0xffff, ColorA: float32(ca) / 0xffff,
		}
	}
	screen.DrawTriangles(vs[:], []uint16{0, 1, 2}, whitePixel, nil)
}

func (g *Game) drawUI(screen *ebiten.Image) {
	ySpace := float32(PortraitSize)

	vector.StrokeLine(screen, 0, ySpace, ScreenWidth, ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, 0, ScreenHeight-ySpace, ScreenWidth, ScreenHeight-ySpace, uiStrokeWidth, PlayerUIColor, false)

	drawText(screen, g.turnNumberString, 16, int(ySpace+16), TextColor)

	g.drawPortraits(screen, ySpace)
	g.drawHealthBars(screen, ySpace)
	g.drawResourceBars(screen, ySpace)
	g.drawActions(screen, ySpace)
}

func (g *Game) drawPortraits(screen *ebiten.Image, ySpace float32) {
	vector.StrokeLine(screen, PortraitSize, 0, PortraitSize, ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize, ScreenHeight-ySpace, PortraitSize, ScreenHeight, uiStrokeWidth, PlayerUIColor, false)
	drawCommanderIcon(screen, g.enemy.commander, 0, 0, PortraitSize)
	drawCommanderIcon(screen, g.player.commander, 0, ScreenHeight-ySpace, PortraitSize)
}

func (g *Game) drawHealthBars(screen *ebiten.Image, ySpace float32) {
	var spaceForHealthBar float32 = ScreenWidth - PortraitSize - ResourceBarSize - ResourceIconSize
	startOfHealthBar := float32(PortraitSize)
	var healthBarSizePlayer float32 = spaceForHealthBar * (float32(g.player.health) / MaxHealth)
	var healthBarSizeEnemy float32 = spaceForHealthBar * (float32(g.enemy.health) / MaxHealth)

	vector.DrawFilledRect(screen, startOfHealthBar, ScreenTop, healthBarSizeEnemy, BarHeight, HealthColor, false)
	vector.DrawFilledRect(screen, startOfHealthBar, ScreenBottom-ySpace, healthBarSizePlayer, BarHeight, HealthColor, false)
	vector.StrokeLine(screen, PortraitSize, ResourceIconSize, ScreenWidth, ResourceIconSize, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize, ScreenHeight-ySpace+ResourceIconSize, ScreenWidth, ScreenHeight-ySpace+ResourceIconSize, uiStrokeWidth, PlayerUIColor, false)
	drawText(screen, g.enemy.healthString, PortraitSize+5, TextHeight*0.75, TextColor)
	drawText(screen, g.player.healthString, PortraitSize+5, int(ScreenHeight-ySpace+TextHeight*0.75), TextColor)
}

func (g *Game) drawResourceBars(screen *ebiten.Image, ySpace float32) {
	spaceForHealthBar := float32(ScreenWidth - PortraitSize - ResourceBarSize - ResourceIconSize)
	startOfResourceBar := float32(PortraitSize) + spaceForHealthBar
	vector.StrokeLine(screen, startOfResourceBar, 0, startOfResourceBar, TextHeight, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, startOfResourceBar, ScreenHeight-ySpace+(TextHeight), startOfResourceBar, ScreenHeight-ySpace, uiStrokeWidth, PlayerUIColor, false)
	drawText(screen, g.enemy.resourceString, int(startOfResourceBar), TextHeight*0.75, TextColor)
	drawText(screen, g.player.resourceString, int(startOfResourceBar), int(ScreenHeight-ySpace+TextHeight*0.75), TextColor)
}

func (g *Game) drawActions(screen *ebiten.Image, ySpace float32) {
	vector.StrokeLine(screen, PortraitSize+ActionSize, TextHeight, PortraitSize+ActionSize, ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize+(2*ActionSize), TextHeight, PortraitSize+(2*ActionSize), ySpace, uiStrokeWidth, EnemyUIColor, false)
	vector.StrokeLine(screen, PortraitSize+ActionSize, ScreenHeight-ySpace+TextHeight, PortraitSize+ActionSize, ScreenHeight, uiStrokeWidth, PlayerUIColor, false)
	vector.StrokeLine(screen, PortraitSize+(2*ActionSize), ScreenHeight-ySpace+TextHeight, PortraitSize+(2*ActionSize), ScreenHeight, uiStrokeWidth, PlayerUIColor, false)

	drawText(screen, fmt.Sprintf("Spawn\nA (%d)", SpawnACost), PortraitSize, TextHeight*01.75, TextColor)
	drawText(screen, fmt.Sprintf("Spawn\nA (%d)", SpawnACost), PortraitSize, int(ScreenHeight-ySpace+TextHeight*1.75), TextColor)
	drawText(screen, fmt.Sprintf("Mine\n(%d)", MineCost), PortraitSize+ActionSize, TextHeight*1.75, TextColor)
	drawText(screen, fmt.Sprintf("Mine\n(%d)", MineCost), PortraitSize+ActionSize, int(ScreenHeight-ySpace+TextHeight*1.75), TextColor)
	drawText(screen, fmt.Sprintf("Spawn\nB (%d)", SpawnBCost), PortraitSize+2*ActionSize, TextHeight*1.75, TextColor)
	drawText(screen, fmt.Sprintf("Spawn\nB (%d)", SpawnBCost), PortraitSize+2*ActionSize, int(ScreenHeight-ySpace+TextHeight*1.75), TextColor)
}

const (
	selectIconScale = 3.0
	selectIconSize  = 32 * selectIconScale
	selectSlotWidth = ScreenWidth / 3
	selectIconY     = ScreenHeight/2 - selectIconSize/2
)

func commanderAt(x, y int) int {
	if float32(y) < selectIconY || float32(y) > selectIconY+selectIconSize+TextHeight*2 {
		return -1
	}
	i := x / selectSlotWidth
	if i < 0 || i >= len(Commanders) {
		return -1
	}
	return i
}

func drawCommanderIcon(screen *ebiten.Image, name string, x, y, size float32) {
	icon, ok := commanderIcons[name]
	if !ok {
		return
	}
	scale := float64(size-uiStrokeWidth*2) / float64(icon.Bounds().Dx())
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x+uiStrokeWidth), float64(y+uiStrokeWidth))
	screen.DrawImage(icon, op)
}

func drawCenteredText(screen *ebiten.Image, s string, centerX, y int) {
	w := measureText(s)
	x := max(0, min(ScreenWidth-w, centerX-w/2))
	drawText(screen, s, x, y, TextColor)
}

func (g *Game) drawCommanderSelect(screen *ebiten.Image) {
	drawCenteredText(screen, "Choose your commander", ScreenWidth/2, int(selectIconY)-40)
	for i, name := range Commanders {
		cx := float32(i*selectSlotWidth + selectSlotWidth/2)
		x := cx - selectIconSize/2
		drawCommanderIcon(screen, name, x, selectIconY, selectIconSize)
		border := GridColor
		if g.player.commander == name {
			border = PlayerUIColor
		}
		vector.StrokeRect(screen, x, selectIconY, selectIconSize, selectIconSize, uiStrokeWidth, border, false)
		drawCenteredText(screen, name, int(cx), int(selectIconY+selectIconSize+TextHeight*1.5))
	}
	if g.player.commander != "" && !g.enemyReady {
		drawCenteredText(screen, "Waiting for opponent...", ScreenWidth/2, int(selectIconY+selectIconSize)+100)
	}
}

func (g *Game) drawGameOver(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{A: 180}, false)
	msg := "You lose"
	if g.playerWon {
		msg = "You win"
	}
	x := (ScreenWidth - measureText(msg)) / 2
	y := (ScreenHeight + uiFont.ascent) / 2
	drawText(screen, msg, x, y, TextColor)
	drawCenteredText(screen, "Click to restart", ScreenWidth/2, y+30)
}

func measureText(s string) int {
	return measureTextWith(uiFont, s)
}

func measureTextWith(f *pixelFont, s string) int {
	widest, cur := 0, 0
	for _, r := range s {
		if r == '\n' {
			cur = 0
			continue
		}
		cur += f.w
		widest = max(widest, cur)
	}
	return widest
}

func drawText(screen *ebiten.Image, s string, x, y int, clr color.Color) {
	drawTextWith(screen, uiFont, s, x, y, clr)
}

// drawTextWith draws s with its first baseline at y, left edge at x.
func drawTextWith(screen *ebiten.Image, f *pixelFont, s string, x, y int, clr color.Color) {
	var op ebiten.DrawImageOptions
	op.ColorScale.ScaleWithColor(clr)
	cx, cy := x, y
	for _, r := range s {
		if r == '\n' {
			cx, cy = x, cy+f.h
			continue
		}
		if r >= firstGlyph && r <= lastGlyph {
			op.GeoM.Reset()
			op.GeoM.Translate(float64(cx), float64(cy-f.ascent))
			screen.DrawImage(f.glyphs[r-firstGlyph], &op)
		}
		cx += f.w
	}
}

func (g *Game) drawParticles(screen *ebiten.Image) {
	now := time.Now()
	for _, p := range g.particles {
		t := float32(now.Sub(p.born).Seconds() / TurnLengthInSeconds)
		if t >= 1 {
			continue
		}
		e := 1 - (1-t)*(1-t)
		vector.DrawFilledRect(screen, p.x+p.dx*e-p.size/2, p.y+p.dy*e-p.size/2, p.size, p.size, p.color, false)
	}
}

func (g *Game) drawDamagePopups(screen *ebiten.Image, large bool) {
	hexRadius, _, _, _, _ := calcGridSize()
	for _, p := range g.popups {
		elapsed := time.Since(p.born)
		if p.large != large || elapsed >= DamagePopupDuration {
			continue
		}
		clr := DamagePopupRed
		if int(elapsed/DamagePopupFlash)%2 == 1 {
			clr = DamagePopupYellow
		}
		s := fmt.Sprintf("%d", p.amount)
		if p.large {
			drawTextWith(screen, uiFont, s, int(p.x)-measureTextWith(uiFont, s)/2, int(p.y-hexRadius*0.6-4), clr)
			continue
		}
		x := int(p.x) - measureTextWith(smallFont, s)/2
		y := int(p.y - hexRadius*0.6 - 4)
		drawTextWith(screen, smallFont, s, x, y, clr)
	}
}
