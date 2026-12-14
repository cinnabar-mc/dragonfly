package model

import (
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
)

// Diode is the model of repeaters and comparators: a slab two pixels tall.
type Diode struct{}

// BBox returns a flat BBox two pixels tall.
func (Diode) BBox(cube.Pos, world.BlockSource) []cube.BBox {
	return []cube.BBox{cube.Box(0, 0, 0, 1, 0.125, 1)}
}

// FaceSolid always returns false.
func (Diode) FaceSolid(cube.Pos, cube.Face, world.BlockSource) bool {
	return false
}
