package block

import (
	"maps"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Dropper is a dropper. It is placed as in the game, but it has no inventory
// and does not react to redstone. Its block actor data is kept as it was read.
type Dropper struct {
	solid

	// Facing is the face items leave through, which faces the player who
	// placed the dropper.
	Facing    cube.Face
	Triggered bool

	data map[string]any
}

// BreakInfo ...
func (Dropper) BreakInfo() BreakInfo {
	return newBreakInfo(3.5, pickaxeHarvestable, pickaxeEffective, oneOf(Dropper{}))
}

// UseOnBlock places the dropper facing the user.
func (d Dropper) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, tx *world.Tx, user item.User, ctx *item.UseContext) bool {
	pos, _, used := firstReplaceable(tx, pos, face, d)
	if !used {
		return false
	}
	place(tx, pos, Dropper{Facing: calculateFace(user, pos)}, user, ctx)
	return placed(ctx)
}

// Activate takes the click as opening the dropper does. Its inventory is not
// implemented, so nothing opens.
func (Dropper) Activate(cube.Pos, cube.Face, *world.Tx, item.User, *item.UseContext) bool {
	return true
}

// WithAmbientState copies whether other is triggered, which redstone decides
// rather than how the dropper was placed.
func (d Dropper) WithAmbientState(other world.Block) (world.Block, bool) {
	o, ok := other.(Dropper)
	if !ok {
		return d, false
	}
	d.Triggered = o.Triggered
	return d, true
}

// EncodeBlock ...
func (d Dropper) EncodeBlock() (string, map[string]any) {
	return "minecraft:dropper", map[string]any{"facing_direction": int32(d.Facing), "triggered_bit": boolByte(d.Triggered)}
}

// EncodeItem ...
func (Dropper) EncodeItem() (string, int16) { return "minecraft:dropper", 0 }

// DecodeNBT keeps data as the dropper's block actor data.
func (d Dropper) DecodeNBT(data map[string]any) any {
	d.data = maps.Clone(data)
	return d
}

// EncodeNBT returns the block actor data the dropper was decoded with, or
// only its ID for a new dropper.
func (d Dropper) EncodeNBT() map[string]any { return actorNBT(d.data, d.BlockActorID()) }

// BlockActorID returns the Bedrock NBT identifier for Dropper.
func (Dropper) BlockActorID() string { return "Dropper" }

// allDroppers enumerates every dropper state.
func allDroppers() (all []world.Block) {
	for _, facing := range cube.Faces() {
		all = append(all, Dropper{Facing: facing}, Dropper{Facing: facing, Triggered: true})
	}
	return
}
