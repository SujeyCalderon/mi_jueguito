package model

import "image/color"

type Position struct {
	X, Y float64
}

type Vector = Position

type ID int64

type UICommandKind int

const (
	UIPlaceTower UICommandKind = iota
	UIPause
	UIResume
)

type UICommand struct {
	Kind UICommandKind
	Pos Position
}

type Color = color.RGBA
