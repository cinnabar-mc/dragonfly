package block

import (
	"maps"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Dispenser is a dispenser. It is placed as in the game, but it has no inventory
// and does not react to redstone. Its block actor data is kept as it was read.
type Dispenser struct {
	solid

	// Facing is the face items leave through, which faces the player who
	// placed the dispenser.
	Facing    cube.Face
	Triggered bool

	data map[string]any
}

// BreakInfo ...
func (Dispenser) BreakInfo() BreakInfo {
	return newBreakInfo(3.5, pickaxeHarvestable, pickaxeEffective, oneOf(Dispenser{}))
}

// UseOnBlock places the dispenser facing the user.
func (d Dispenser) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, tx *world.Tx, user item.User, ctx *item.UseContext) bool {
	pos, _, used := firstReplaceable(tx, pos, face, d)
	if !used {
		return false
	}
	place(tx, pos, Dispenser{Facing: calculateFace(user, pos)}, user, ctx)
	return placed(ctx)
}

// Activate takes the click as opening the dispenser does. Its inventory is not
// implemented, so nothing opens.
func (Dispenser) Activate(cube.Pos, cube.Face, *world.Tx, item.User, *item.UseContext) bool {
	return true
}

// WithAmbientState copies whether other is triggered, which redstone decides
// rather than how the dispenser was placed.
func (d Dispenser) WithAmbientState(other world.Block) (world.Block, bool) {
	o, ok := other.(Dispenser)
	if !ok {
		return d, false
	}
	d.Triggered = o.Triggered
	return d, true
}

// EncodeBlock ...
func (d Dispenser) EncodeBlock() (string, map[string]any) {
	return "minecraft:dispenser", map[string]any{"facing_direction": int32(d.Facing), "triggered_bit": boolByte(d.Triggered)}
}

// EncodeItem ...
func (Dispenser) EncodeItem() (string, int16) { return "minecraft:dispenser", 0 }

// DecodeNBT keeps data as the dispenser's block actor data.
func (d Dispenser) DecodeNBT(data map[string]any) any {
	d.data = maps.Clone(data)
	return d
}

// EncodeNBT returns the block actor data the dispenser was decoded with, or
// only its ID for a new dispenser.
func (d Dispenser) EncodeNBT() map[string]any { return actorNBT(d.data, d.BlockActorID()) }

// BlockActorID returns the Bedrock NBT identifier for Dispenser.
func (Dispenser) BlockActorID() string { return "Dispenser" }

// actorNBT returns a copy of data, the block actor data a block was decoded
// with, that also holds the block actor id.
func actorNBT(data map[string]any, id string) map[string]any {
	m := maps.Clone(data)
	if m == nil {
		m = make(map[string]any, 1)
	}
	m["id"] = id
	return m
}

// allDispensers enumerates every dispenser state.
func allDispensers() (all []world.Block) {
	for _, facing := range cube.Faces() {
		all = append(all, Dispenser{Facing: facing}, Dispenser{Facing: facing, Triggered: true})
	}
	return
}
