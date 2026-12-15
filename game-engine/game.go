package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	GridWidth           = 15
	GridHeight          = 12
	MaxHealth           = 100
	TurnLengthInSeconds = 0.6
	DamagePopupDuration = time.Duration(TurnLengthInSeconds * 0.5 * 1e9)
	DamagePopupFlash    = DamagePopupDuration / 3
)

type Game struct {
	state            GameState
	playerWon        bool
	enemyReady       bool
	player           Player
	enemy            Player
	turnNumber       int
	turnNumberString string
	timeAtLastTurn   time.Time
	statusMsg        string
	grid             [GridWidth][GridHeight]Cell
	lastTime         time.Time
	timeAcc          float64
	selected         *Unit
	dragging         bool
	dragStart        [2]int
	dragLast         [2]int
	mines            []*MineZone
	placingMine      bool
	gameOverAt       time.Time
	popups           []damagePopup
	particles        []particle
}

type particle struct {
	x, y, dx, dy float32
	size         float32
	color        color.RGBA
	born         time.Time
}

type damagePopup struct {
	x, y   float32
	amount int
	born   time.Time
	large  bool
}

func NewGame() *Game {
	var grid [GridWidth][GridHeight]Cell

	g := &Game{
		player:           Player{health: MaxHealth, units: []*Unit{}, resources: 3, commander: ""},
		enemy:            Player{health: MaxHealth, units: []*Unit{}, resources: 3, commander: ""},
		turnNumber:       1,
		turnNumberString: "Turn 1",
		statusMsg:        "Ready - Touch/Click to Move",
		grid:             grid,
		lastTime:         time.Now(),
		timeAcc:          0.0,
	}
	g.enemy.commander, g.enemyReady = pollOpponentCommander()
	return g
}

func (g *Game) Assertions() {
	if g.player.health < 0 {
		g.player.health = 0
	}
	if g.enemy.health < 0 {
		g.enemy.health = 0
	}

	g.turnNumberString = fmt.Sprintf("Turn %d", g.turnNumber)
	g.player.healthString = fmt.Sprintf("%d / %d", g.player.health, MaxHealth)
	g.enemy.healthString = fmt.Sprintf("%d / %d", g.enemy.health, MaxHealth)
	g.player.resourceString = fmt.Sprintf("%d", g.player.resources)
	g.enemy.resourceString = fmt.Sprintf("%d", g.enemy.resources)
}

// Placeholder until multiplayer: random pick, always ready.
func pollOpponentCommander() (string, bool) {
	return Commanders[rand.Intn(len(Commanders))], true
}

func (g *Game) updateCommanderSelect() {
	if g.player.commander == "" {
		if x, y, ok := justPressedPoint(); ok {
			if i := commanderAt(x, y); i >= 0 {
				g.player.commander = Commanders[i]
			}
		}
	}
	if g.enemy.commander == "" {
		g.enemy.commander, g.enemyReady = pollOpponentCommander()
	}
	if g.player.commander != "" && g.enemyReady && g.enemy.commander != "" {
		g.state = StatePlaying
		g.lastTime = time.Now()
		g.timeAcc = 0
	}
	g.Assertions()
}

func justPressedPoint() (int, int, bool) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		return x, y, true
	}
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		x, y := ebiten.TouchPosition(ids[0])
		return x, y, true
	}
	return 0, 0, false
}

func (g *Game) Update() error {
	if g.state == StateCommanderSelect {
		g.updateCommanderSelect()
		return nil
	}

	if g.state == StateGameOver {
		// Short delay so a stray click doesn't skip the result.
		if _, _, ok := justPressedPoint(); ok && time.Since(g.gameOverAt) > 700*time.Millisecond {
			*g = *NewGame()
		}
		return nil
	}

	if g.lastTime.IsZero() {
		g.lastTime = time.Now()
		return nil
	}
	now := time.Now()
	dt := now.Sub(g.lastTime).Seconds()
	g.timeAcc += dt
	g.lastTime = now

	g.expirePopups(now)
	g.expireParticles(now)
	g.updateTurn()
	g.handleInput()
	g.Assertions()
	g.checkGameOver()

	return nil
}

// If both hit zero on the same turn tick the player loses.
func (g *Game) explode(u *Unit) {
	hexRadius, _, _, _, _ := calcGridSize()
	now := time.Now()
	n := 10 + rand.Intn(10)
	for i := 0; i < n; i++ {
		angle := rand.Float64() * 2 * math.Pi
		reach := float64(hexRadius) * 1.5 * (0.5 + 0.5*rand.Float64())
		g.particles = append(g.particles, particle{
			x: u.X, y: u.Y,
			dx:    float32(math.Cos(angle) * reach),
			dy:    float32(math.Sin(angle) * reach),
			size:  float32(3 + rand.Intn(5)),
			color: color.RGBA{R: 255, G: uint8(rand.Intn(256)), A: 255},
			born:  now,
		})
	}
}

func (g *Game) expireParticles(now time.Time) {
	live := g.particles[:0]
	for _, p := range g.particles {
		if now.Sub(p.born).Seconds() < TurnLengthInSeconds {
			live = append(live, p)
		}
	}
	g.particles = live
}

func (g *Game) expirePopups(now time.Time) {
	live := g.popups[:0]
	for _, p := range g.popups {
		if now.Sub(p.born) < DamagePopupDuration {
			live = append(live, p)
		}
	}
	g.popups = live
}

func (g *Game) checkGameOver() {
	if g.player.health <= 0 {
		g.state = StateGameOver
		g.playerWon = false
		g.gameOverAt = time.Now()
	} else if g.enemy.health <= 0 {
		g.state = StateGameOver
		g.playerWon = true
		g.gameOverAt = time.Now()
	}
}

func (g *Game) updateTurn() {
	if g.timeAcc >= TurnLengthInSeconds {
		g.timeAcc -= TurnLengthInSeconds
		g.turnNumber += 1
		g.player.resources += 1
		g.enemy.resources += 1
		g.resolveCombat()
		g.attackPlayers()
		g.moveUnits()
		g.enemyAI()
		g.resolveMines()
	}
}

func inActionSlot(x, y, slot int) bool {
	top := float32(ScreenHeight - PortraitSize + TextHeight)
	left := float32(PortraitSize) + float32(slot)*ActionSize
	return float32(x) >= left && float32(x) < left+ActionSize &&
		float32(y) >= top && y < ScreenHeight
}

func (g *Game) spawnUnit(owner *Player, spec UnitSpec, dir Direction) bool {
	if owner.resources < spec.Cost {
		return false
	}
	row := GridHeight - 1
	if owner == &g.enemy {
		row = 0
	}
	var free []int
	for col := range g.grid {
		if g.grid[col][row].unitInside == nil {
			free = append(free, col)
		}
	}
	if len(free) == 0 {
		return false
	}
	col := free[rand.Intn(len(free))]
	x, y := hexCenter(col, row)
	u := &Unit{
		X:             x,
		Y:             y,
		Health:        spec.Health,
		MaxHealth:     spec.Health,
		Attack:        spec.Attack,
		Defense:       spec.Defense,
		MoveFreq:      spec.MoveFreq,
		Type:          spec.Type,
		Owner:         owner,
		Color:         spec.Color,
		MoveDirection: dir,
	}
	g.grid[col][row].unitInside = u
	owner.units = append(owner.units, u)
	owner.resources -= spec.Cost
	return true
}

func (g *Game) enemyAI() {
	var options []UnitSpec
	for _, s := range SpawnableUnits {
		if g.enemy.resources >= s.Cost {
			options = append(options, s)
		}
	}
	if len(options) == 0 || rand.Intn(2) == 0 {
		return
	}
	g.spawnUnit(&g.enemy, options[rand.Intn(len(options))], DirDown)
}

// Odd columns sit half a hex lower than even columns.
func neighbor(col, row int, dir Direction) (int, int) {
	odd := col%2 == 1
	switch dir {
	case DirUp:
		return col, row - 1
	case DirDown:
		return col, row + 1
	case DirUpRight:
		if odd {
			return col + 1, row
		}
		return col + 1, row - 1
	case DirDownRight:
		if odd {
			return col + 1, row + 1
		}
		return col + 1, row
	case DirUpLeft:
		if odd {
			return col - 1, row
		}
		return col - 1, row - 1
	default: // DirDownLeft
		if odd {
			return col - 1, row + 1
		}
		return col - 1, row
	}
}

func (g *Game) moveUnits() {
	for _, p := range []*Player{&g.player, &g.enemy} {
		for _, u := range p.units {
			if len(g.adjacentEnemies(u)) > 0 {
				continue
			}
			u.TurnsSinceMove++
			if u.TurnsSinceMove < u.MoveFreq {
				continue
			}
			u.TurnsSinceMove = 0
			col, row, ok := g.cellOf(u)
			if !ok {
				continue
			}
			nc, nr := neighbor(col, row, u.MoveDirection)
			if nc < 0 || nc >= GridWidth || nr < 0 || nr >= GridHeight || g.grid[nc][nr].unitInside != nil {
				continue
			}
			g.grid[col][row].unitInside = nil
			g.grid[nc][nr].unitInside = u
			u.X, u.Y = hexCenter(nc, nr)
		}
	}
}

func (g *Game) adjacentEnemies(u *Unit) []*Unit {
	col, row, ok := g.cellOf(u)
	if !ok {
		return nil
	}
	var out []*Unit
	for d := DirUp; d <= DirUpLeft; d++ {
		nc, nr := neighbor(col, row, d)
		if nc < 0 || nc >= GridWidth || nr < 0 || nr >= GridHeight {
			continue
		}
		if o := g.grid[nc][nr].unitInside; o != nil && o.Owner != u.Owner {
			out = append(out, o)
		}
	}
	return out
}

// Damage is simultaneous: each unit takes attacker.Attack - self.Defense from every adjacent enemy.
func (g *Game) resolveCombat() {
	damage := map[*Unit]int{}
	for _, p := range []*Player{&g.player, &g.enemy} {
		for _, u := range p.units {
			for _, o := range g.adjacentEnemies(u) {
				if dmg := o.Attack - u.Defense; dmg > 0 {
					damage[u] += dmg
				}
			}
		}
	}
	now := time.Now()
	for u, dmg := range damage {
		u.Health -= dmg
		g.popups = append(g.popups, damagePopup{x: u.X, y: u.Y, amount: dmg, born: now})
	}
	for _, p := range []*Player{&g.player, &g.enemy} {
		alive := p.units[:0]
		for _, u := range p.units {
			if u.Health > 0 {
				alive = append(alive, u)
				continue
			}
			g.explode(u)
			if c, r, ok := g.cellOf(u); ok {
				g.grid[c][r].unitInside = nil
			}
			if g.selected == u {
				g.selected = nil
				g.dragging = false
			}
		}
		p.units = alive
	}
}

func (g *Game) attackPlayers() {
	now := time.Now()
	hit := func(u *Unit) {
		g.popups = append(g.popups, damagePopup{x: u.X, y: u.Y, amount: u.Attack, born: now, large: true})
	}
	for _, u := range g.player.units {
		if _, r, ok := g.cellOf(u); ok && r == 0 {
			g.enemy.health -= u.Attack
			hit(u)
		}
	}
	for _, u := range g.enemy.units {
		if _, r, ok := g.cellOf(u); ok && r == GridHeight-1 {
			g.player.health -= u.Attack
			hit(u)
		}
	}
}

func mineCells(col, row int) [][2]int {
	cells := [][2]int{{col, row}}
	for d := DirUp; d <= DirUpLeft; d++ {
		nc, nr := neighbor(col, row, d)
		if nc >= 0 && nc < GridWidth && nr >= 0 && nr < GridHeight {
			cells = append(cells, [2]int{nc, nr})
		}
	}
	return cells
}

func cellAtPoint(x, y int) (int, int, bool) {
	hexRadius, _, _, _, _ := calcGridSize()
	best := float64(hexRadius)
	bc, br, found := 0, 0, false
	for c := 0; c < GridWidth; c++ {
		for r := 0; r < GridHeight; r++ {
			cx, cy := hexCenter(c, r)
			if d := math.Hypot(float64(float32(x)-cx), float64(float32(y)-cy)); d <= best {
				best, bc, br, found = d, c, r, true
			}
		}
	}
	return bc, br, found
}

func (g *Game) handleMinePlacement() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.placingMine = false
		return
	}
	x, y, ok := justPressedPoint()
	if !ok {
		return
	}
	if c, r, hit := cellAtPoint(x, y); hit && g.player.resources >= MineCost {
		g.mines = append(g.mines, &MineZone{Owner: &g.player, Cells: mineCells(c, r), Charges: MineCharges})
		g.player.resources -= MineCost
		g.resolveMines()
	}
	g.placingMine = false
}

func (g *Game) removeUnit(u *Unit) {
	g.explode(u)
	if c, r, ok := g.cellOf(u); ok {
		g.grid[c][r].unitInside = nil
	}
	if o := u.Owner; o != nil {
		alive := o.units[:0]
		for _, x := range o.units {
			if x != u {
				alive = append(alive, x)
			}
		}
		o.units = alive
	}
	if g.selected == u {
		g.selected = nil
		g.dragging = false
	}
}

func (g *Game) resolveMines() {
	for _, m := range g.mines {
		for _, p := range []*Player{&g.player, &g.enemy} {
			if p == m.Owner {
				continue
			}
			for _, u := range append([]*Unit(nil), p.units...) {
				if m.Charges <= 0 {
					break
				}
				if c, r, ok := g.cellOf(u); ok && m.contains(c, r) {
					g.removeUnit(u)
					m.Charges--
				}
			}
		}
	}
	live := g.mines[:0]
	for _, m := range g.mines {
		if m.Charges > 0 {
			live = append(live, m)
		}
	}
	g.mines = live
}

func (g *Game) cellOf(u *Unit) (int, int, bool) {
	for c := range g.grid {
		for r := range g.grid[c] {
			if g.grid[c][r].unitInside == u {
				return c, r, true
			}
		}
	}
	return 0, 0, false
}

// Offsets to each neighbouring hex centre, in hex radii. Keep in sync with hexCenter / neighbor.
var dirVectors = [6][2]float64{
	DirUp:        {0, -2},
	DirUpRight:   {1.5, -1},
	DirDownRight: {1.5, 1},
	DirDown:      {0, 2},
	DirDownLeft:  {-1.5, 1},
	DirUpLeft:    {-1.5, -1},
}

func directionFromVector(dx, dy float64) Direction {
	l := math.Hypot(dx, dy)
	best, bestDot := DirUp, -2.0
	for d, v := range dirVectors {
		dot := (dx*v[0] + dy*v[1]) / (l * math.Hypot(v[0], v[1]))
		if dot > bestDot {
			best, bestDot = Direction(d), dot
		}
	}
	return best
}

func arrowEndpoints(u *Unit, d Direction, hexRadius float32) (tailX, tailY, tipX, tipY float32) {
	v := dirVectors[d]
	l := math.Hypot(v[0], v[1])
	ux, uy := float32(v[0]/l), float32(v[1]/l)
	return u.X + ux*hexRadius*0.7, u.Y + uy*hexRadius*0.7, u.X + ux*hexRadius*1.4, u.Y + uy*hexRadius*1.4
}

func currentPointer() (int, int, bool) {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		return x, y, true
	}
	if ids := ebiten.AppendTouchIDs(nil); len(ids) > 0 {
		x, y := ebiten.TouchPosition(ids[0])
		return x, y, true
	}
	return 0, 0, false
}

func (g *Game) unitAt(x, y int) *Unit {
	hexRadius, _, _, _, _ := calcGridSize()
	for _, u := range g.player.units {
		if math.Hypot(float64(float32(x)-u.X), float64(float32(y)-u.Y)) <= float64(hexRadius) {
			return u
		}
	}
	return nil
}

func (g *Game) arrowAt(x, y int) (Direction, bool) {
	hexRadius, _, _, _, _ := calcGridSize()
	for d := DirUp; d <= DirUpLeft; d++ {
		tx, ty, hx, hy := arrowEndpoints(g.selected, d, hexRadius)
		mx, my := (tx+hx)/2, (ty+hy)/2
		if math.Hypot(float64(float32(x)-mx), float64(float32(y)-my)) <= float64(hexRadius)*0.4 {
			return d, true
		}
	}
	return 0, false
}

func (g *Game) handleUnitSelection() {
	hexRadius, _, _, _, _ := calcGridSize()
	x, y, down := currentPointer()
	if g.dragging {
		if down {
			g.dragLast = [2]int{x, y}
		} else {
			g.dragging = false
			dx := float64(g.dragLast[0] - g.dragStart[0])
			dy := float64(g.dragLast[1] - g.dragStart[1])
			if g.selected != nil && math.Hypot(dx, dy) >= float64(hexRadius)*0.5 {
				g.selected.MoveDirection = directionFromVector(dx, dy)
				g.selected = nil
			}
		}
	}

	px, py, ok := justPressedPoint()
	if !ok {
		return
	}
	if g.selected != nil {
		if d, hit := g.arrowAt(px, py); hit {
			g.selected.MoveDirection = d
			g.selected = nil
			return
		}
	}
	if u := g.unitAt(px, py); u != nil {
		g.selected = u
		g.dragging = true
		g.dragStart = [2]int{px, py}
		g.dragLast = g.dragStart
		return
	}
	g.selected = nil
}

func (g *Game) handleInput() {
	if g.placingMine {
		g.handleMinePlacement()
		return
	}
	g.handleUnitSelection()
	if x, y, ok := justPressedPoint(); ok {
		if inActionSlot(x, y, 0) {
			g.spawnUnit(&g.player, UnitASpec, DirUp)
		} else if inActionSlot(x, y, 2) {
			g.spawnUnit(&g.player, UnitBSpec, DirUp)
		} else if inActionSlot(x, y, 1) && g.player.resources >= MineCost {
			g.placingMine = true
			g.selected = nil
			g.dragging = false
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		cx, cy := ebiten.CursorPosition()
		tempTime := time.Now()
		timeElapsed := tempTime.Sub(g.timeAtLastTurn)
		g.statusMsg = fmt.Sprintf("Moved Unit to (%d, %d), time elapsed is %s", cx, cy, timeElapsed.String())
		g.timeAtLastTurn = tempTime
		g.turnNumber += 1
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
