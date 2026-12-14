package block

import (
	"maps"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Piston is a piston or sticky piston. It is placed as in the game, but it
// does not push blocks. Its block actor data is kept as it was read.
type Piston struct {
	solid
	transparent

	// Facing is the face the piston pushes from, which faces the player who
	// placed it.
	Facing cube.Face
	Sticky bool

	data map[string]any
}

// BreakInfo ...
func (p Piston) BreakInfo() BreakInfo {
	return newBreakInfo(1.5, alwaysHarvestable, pickaxeEffective, oneOf(Piston{Sticky: p.Sticky}))
}

// UseOnBlock places the piston facing the user.
func (p Piston) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, tx *world.Tx, user item.User, ctx *item.UseContext) bool {
	pos, _, used := firstReplaceable(tx, pos, face, p)
	if !used {
		return false
	}
	place(tx, pos, Piston{Facing: calculateFace(user, pos), Sticky: p.Sticky}, user, ctx)
	return placed(ctx)
}

// EncodeBlock ...
func (p Piston) EncodeBlock() (string, map[string]any) {
	name := "minecraft:piston"
	if p.Sticky {
		name = "minecraft:sticky_piston"
	}
	return name, map[string]any{"facing_direction": world.FacingDirection(name, p.Facing)}
}

// EncodeItem ...
func (p Piston) EncodeItem() (string, int16) {
	if p.Sticky {
		return "minecraft:sticky_piston", 0
	}
	return "minecraft:piston", 0
}

// DecodeNBT keeps data as the piston's block actor data.
func (p Piston) DecodeNBT(data map[string]any) any {
	p.data = maps.Clone(data)
	return p
}

// EncodeNBT returns the block actor data the piston was decoded with, or
// only its ID for a new piston.
func (p Piston) EncodeNBT() map[string]any { return actorNBT(p.data, p.BlockActorID()) }

// BlockActorID returns the Bedrock NBT identifier for Piston.
func (Piston) BlockActorID() string { return "PistonArm" }

// allPistons enumerates every piston and sticky piston state.
func allPistons() (all []world.Block) {
	for _, facing := range cube.Faces() {
		all = append(all, Piston{Facing: facing}, Piston{Facing: facing, Sticky: true})
	}
	return
}
