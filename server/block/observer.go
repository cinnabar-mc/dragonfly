package block

import (
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Observer is an observer. It is placed as in the game, but it does not watch
// for changes or give off a signal.
type Observer struct {
	solid

	// Facing is the face the observer watches through, which points the way
	// the player who placed it was looking.
	Facing  cube.Face
	Powered bool
}

// BreakInfo ...
func (o Observer) BreakInfo() BreakInfo {
	return newBreakInfo(3, pickaxeHarvestable, pickaxeEffective, oneOf(Observer{}))
}

// UseOnBlock places the observer watching away from the user.
func (o Observer) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, tx *world.Tx, user item.User, ctx *item.UseContext) bool {
	pos, _, used := firstReplaceable(tx, pos, face, o)
	if !used {
		return false
	}
	place(tx, pos, Observer{Facing: calculateFace(user, pos).Opposite()}, user, ctx)
	return placed(ctx)
}

// WithAmbientState copies whether other is powered, which what it sees
// decides rather than how the observer was placed.
func (o Observer) WithAmbientState(other world.Block) (world.Block, bool) {
	b, ok := other.(Observer)
	if !ok {
		return o, false
	}
	o.Powered = b.Powered
	return o, true
}

// EncodeBlock ...
func (o Observer) EncodeBlock() (string, map[string]any) {
	return "minecraft:observer", map[string]any{"minecraft:facing_direction": o.Facing.String(), "powered_bit": boolByte(o.Powered)}
}

// EncodeItem ...
func (Observer) EncodeItem() (string, int16) { return "minecraft:observer", 0 }

// allObservers enumerates every observer state.
func allObservers() (all []world.Block) {
	for _, facing := range cube.Faces() {
		all = append(all, Observer{Facing: facing}, Observer{Facing: facing, Powered: true})
	}
	return
}
