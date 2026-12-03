package main

import (
	"fmt"
	// "image/color"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	GridWidth           = 15
	GridHeight          = 12
	MaxHealth           = 255
	TurnLengthInSeconds = 0.6
)

type Game struct {
	player           Player
	enemy            Player
	turnNumber       int
	turnNumberString string
	timeAtLastTurn   time.Time
	statusMsg        string
	grid             [GridWidth][GridHeight]Cell
	lastTime         time.Time
	timeAcc          float64
}

func NewGame() *Game {
	var grid [GridWidth][GridHeight]Cell

	g := &Game{
		player:           Player{health: MaxHealth, units: []*Unit{}, resources: 3, commander: "karellan"},
		enemy:            Player{health: MaxHealth, units: []*Unit{}, resources: 3, commander: "zohar"},
		turnNumber:       1,
		turnNumberString: "Turn 1",
		statusMsg:        "Ready - Touch/Click to Move",
		grid:             grid,
		lastTime:         time.Now(),
		timeAcc:          0.0,
	}
	// g.registerJSCallbacks()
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

func (g *Game) Update() error {

	// delta time
	if g.lastTime.IsZero() {
		g.lastTime = time.Now()
		return nil
	}
	now := time.Now()
	dt := now.Sub(g.lastTime).Seconds()
	g.timeAcc += dt
	g.lastTime = now

	g.updateTurn()
	g.handleInput()
	g.Assertions()

	return nil
}

func (g *Game) updateTurn() {
	// TURN TICK
	if g.timeAcc >= TurnLengthInSeconds {
		g.timeAcc -= TurnLengthInSeconds
		g.turnNumber += 1
		g.player.health -= rand.Int() % 5
		g.enemy.health -= rand.Int() % 5
		g.player.resources += 1
		g.enemy.resources += 1
	}
}

func (g *Game) handleInput() {
	// Handle Touch or Click input
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		cx, cy := ebiten.CursorPosition()
		tempTime := time.Now()
		timeElapsed := tempTime.Sub(g.timeAtLastTurn)
		g.statusMsg = fmt.Sprintf("Moved Unit to (%d, %d), time elapsed is %s", cx, cy, timeElapsed.String())
		g.timeAtLastTurn = tempTime
		g.turnNumber += 1
		// g.notifyJSStateChange()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		// var temp Unit = generateUnit()
		// temp.X = rand.Float32() * 360
		// temp.Y = rand.Float32() * 640
		// temp.Color = color.RGBA{R: uint8(rand.Intn(255)), G: uint8(rand.Intn(255)), B: uint8(rand.Intn(255)), A: uint8(rand.Intn(255))}
		// g.player.units = append(g.player.units, &temp)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
