package block

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// blockSource is a world of only the blocks it is given.
type blockSource map[cube.Pos]world.Block

func (s blockSource) Block(pos cube.Pos) world.Block {
	if b, ok := s[pos]; ok {
		return b
	}
	return Air{}
}

func TestExposure(t *testing.T) {
	box := cube.Box(0, 0, 0, 1, 1, 1).Translate(mgl64.Vec3{10, 0, 0})
	origin := mgl64.Vec3{0, 0.5, 0.5}

	if got := (ExplosionConfig{}).Exposure(blockSource{}, origin, box); got != 1 {
		t.Fatalf("open line of sight = %v, want 1", got)
	}

	// A wall of stone across the path stops every ray.
	walled := blockSource{}
	for y := -1; y <= 2; y++ {
		for z := -1; z <= 2; z++ {
			walled[cube.Pos{5, y, z}] = Stone{}
		}
	}
	if got := (ExplosionConfig{}).Exposure(walled, origin, box); got != 0 {
		t.Fatalf("fully walled off = %v, want 0", got)
	}

	// A degenerate box has nothing to sample.
	degenerate := cube.Box(0, 0, 0, 0, 0, 0)
	if got := (ExplosionConfig{}).Exposure(blockSource{}, mgl64.Vec3{}, degenerate); got != 1 {
		t.Fatalf("point box at the origin = %v, want 1 (nothing can occlude it)", got)
	}
}

// countingSource counts how often each block of open air is read.
type countingSource map[cube.Pos]int

func (s countingSource) Block(pos cube.Pos) world.Block {
	s[pos]++
	return Air{}
}

func TestExposure_ReadsNearbyBlocksOnce(t *testing.T) {
	src := countingSource{}
	(ExplosionConfig{}).Exposure(src, mgl64.Vec3{.5, .5, .5}, cube.Box(2.2, 0, .2, 2.8, 1.8, .8))
	for pos, reads := range src {
		if reads != 1 {
			t.Errorf("block %v was read %d times, want once", pos, reads)
		}
	}
}

func TestExplosionImpact(t *testing.T) {
	origin := mgl64.Vec3{0, .5, .5}
	entityPos := mgl64.Vec3{2, .5, .5}
	box := cube.Box(1.7, 0, .2, 2.3, 1.8, .8)
	cfg := ExplosionConfig{}
	if got := ExplosionImpactUpperBound(origin, 5, entityPos); got != .8 {
		t.Fatalf("upper bound = %v, want .8", got)
	}
	if got := cfg.Impact(blockSource{}, origin, 5, entityPos, box); got != .8 {
		t.Fatalf("open impact = %v, want .8", got)
	}
	walled := blockSource{}
	for y := -1; y <= 2; y++ {
		for z := -1; z <= 2; z++ {
			walled[cube.Pos{1, y, z}] = Stone{}
		}
	}
	if got := cfg.Impact(walled, origin, 5, entityPos, box); got != 0 {
		t.Fatalf("walled impact = %v, want 0", got)
	}
	if got := cfg.Impact(blockSource{}, origin, 5, mgl64.Vec3{11, .5, .5}, box); got != 0 {
		t.Fatalf("out-of-range impact = %v, want 0", got)
	}
	if got := ExplosionDamage(5, .8); got != 51 {
		t.Fatalf("raw damage = %v, want 51", got)
	}
}

// liquidSource adds liquids to blockSource.
type liquidSource struct {
	blockSource
	liquids map[cube.Pos]world.Liquid
}

func (s liquidSource) Liquid(pos cube.Pos) (world.Liquid, bool) {
	l, ok := s.liquids[pos]
	return l, ok
}

// Underwater suppression needs a source that knows about liquids.
func TestExposure_UnderwaterSuppressionNeedsALiquidSource(t *testing.T) {
	box := cube.Box(0, 0, 0, 1, 1, 1).Translate(mgl64.Vec3{10, 0, 0})
	origin := mgl64.Vec3{0, 0.5, 0.5}
	cfg := ExplosionConfig{SuppressUnderwaterImpact: true}

	water := map[cube.Pos]world.Liquid{}
	for y := -1; y <= 2; y++ {
		for z := -1; z <= 2; z++ {
			water[cube.Pos{5, y, z}] = Water{Depth: 8}
		}
	}
	if got := cfg.Exposure(liquidSource{blockSource{}, water}, origin, box); got != 0 {
		t.Fatalf("water wall with a LiquidSource = %v, want 0", got)
	}
	// The same wall, but the source cannot see liquids.
	if got := cfg.Exposure(blockSource{}, origin, box); got != 1 {
		t.Fatalf("block-only source = %v, want 1", got)
	}
}
