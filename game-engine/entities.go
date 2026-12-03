package main

import (
	"image/color"
)

type Player struct {
	health         int
	healthString   string
	units          []*Unit
	resources      int
	resourceString string
	commander      string
}

type Direction int

const (
	DirUp Direction = iota
	DirUpRight
	DirDownRight
	DirDown
	DirDownLeft
	DirUpLeft
)

const (
	UnitAAttack   = 1
	UnitADefense  = 0
	UnitAHealth   = 5
	UnitAMoveFreq = 3
	UnitAType     = "A"
)

const SpawnACost = 5

var UnitAColor = color.RGBA{R: 150, G: 255, B: 0, A: 255}

const (
	UnitBAttack   = 4
	UnitBDefense  = 2
	UnitBHealth   = 20
	UnitBMoveFreq = 2
	UnitBType     = "B"
)

const SpawnBCost = 15

var UnitBColor = color.RGBA{R: 80, G: 160, B: 255, A: 255}

type UnitSpec struct {
	Type     string
	Attack   int
	Defense  int
	Health   int
	MoveFreq int
	Cost     int
	Color    color.RGBA
}

var (
	UnitASpec = UnitSpec{UnitAType, UnitAAttack, UnitADefense, UnitAHealth, UnitAMoveFreq, SpawnACost, UnitAColor}
	UnitBSpec = UnitSpec{UnitBType, UnitBAttack, UnitBDefense, UnitBHealth, UnitBMoveFreq, SpawnBCost, UnitBColor}

	// SpawnableUnits lists the specs in action-button order (slot 0 = A, slot 2 = B).
	SpawnableUnits = []UnitSpec{UnitASpec, UnitBSpec}
)

type Unit struct {
	X        float32
	Y        float32
	Health   int
	Attack   int
	Defense  int
	MoveFreq int
	Type     string
	Owner    *Player
	Color    color.RGBA

	MaxHealth      int
	MoveDirection  Direction
	TurnsSinceMove int
}

func generateUnit() Unit {
	return Unit{
		X:        0.0,
		Y:        0.0,
		Health:   10,
		Attack:   3,
		Defense:  2,
		MoveFreq: 3,
		Type:     "default",
		Owner:    nil,
		Color:    color.RGBA{R: 180, G: 180, B: 180, A: 255},
	}
}

type Cell struct {
	isResourceArea bool
	unitInside     *Unit
	isAttackRange  bool
}

var Commanders = [3]string{"Overlord", "A.M.", "Navigator"}

type GameState int

const (
	StateCommanderSelect GameState = iota
	StatePlaying
	StateGameOver
)

const (
	MineCost    = 10
	MineCharges = 3
)

type MineZone struct {
	Owner   *Player
	Cells   [][2]int
	Charges int
}

func (m *MineZone) contains(col, row int) bool {
	for _, c := range m.Cells {
		if c[0] == col && c[1] == row {
			return true
		}
	}
	return false
}
