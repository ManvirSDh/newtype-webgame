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
