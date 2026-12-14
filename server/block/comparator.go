package block

import (
	"maps"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/block/model"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Comparator is a redstone comparator. It is placed as in the game, but it
// does not carry a redstone signal. Its block actor data is kept as it was
// read.
type Comparator struct {
	transparent

	// Facing is the side the main signal enters from, which faces the player
	// who placed the comparator.
	Facing    cube.Direction
	Powered   bool
	OutputLit bool
	// Subtract is true in subtract mode and false in compare mode.
	Subtract bool

	data map[string]any
}

// Model ...
func (Comparator) Model() world.BlockModel { return model.Diode{} }

// BreakInfo ...
func (Comparator) BreakInfo() BreakInfo {
	return newBreakInfo(0, alwaysHarvestable, nothingEffective, oneOf(Comparator{}))
}

// UseOnBlock places the comparator on a solid top face in compare mode, with
// its input towards the user.
func (c Comparator) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, tx *world.Tx, user item.User, ctx *item.UseContext) bool {
	pos, _, used := firstReplaceable(tx, pos, face, c)
	if !used || !diodeSupported(tx, pos) {
		return false
	}
	place(tx, pos, Comparator{Facing: user.Rotation().Direction().Opposite()}, user, ctx)
	return placed(ctx)
}

// Activate takes the click, as the game does to change the comparator's
// setting, so nothing is placed against it.
func (Comparator) Activate(cube.Pos, cube.Face, *world.Tx, item.User, *item.UseContext) bool {
	return true
}

// WithAmbientState copies whether other is powered and lit, which the circuit
// decides rather than how the comparator was placed.
func (c Comparator) WithAmbientState(other world.Block) (world.Block, bool) {
	o, ok := other.(Comparator)
	if !ok {
		return c, false
	}
	c.Powered, c.OutputLit = o.Powered, o.OutputLit
	return c, true
}

// EncodeBlock encodes the comparator's palette state.
func (c Comparator) EncodeBlock() (string, map[string]any) {
	name := "minecraft:unpowered_comparator"
	if c.Powered {
		name = "minecraft:powered_comparator"
	}
	return name, map[string]any{
		"minecraft:cardinal_direction": c.Facing.String(),
		"output_lit_bit":               boolByte(c.OutputLit),
		"output_subtract_bit":          boolByte(c.Subtract),
	}
}

// DecodeNBT keeps data as the comparator's block actor data.
func (c Comparator) DecodeNBT(data map[string]any) any {
	c.data = maps.Clone(data)
	return c
}

// EncodeNBT returns the block actor data the comparator was decoded with, or
// only its ID for a new comparator.
func (c Comparator) EncodeNBT() map[string]any { return actorNBT(c.data, c.BlockActorID()) }

// BlockActorID returns the Bedrock NBT identifier shared by powered and
// unpowered comparators.
func (Comparator) BlockActorID() string { return "Comparator" }

// EncodeItem returns the shared item identity of powered and unpowered states.
func (Comparator) EncodeItem() (string, int16) { return "minecraft:comparator", 0 }

// allComparators enumerates every comparator state.
func allComparators() (all []world.Block) {
	for _, facing := range cube.Directions() {
		for _, powered := range []bool{false, true} {
			for _, lit := range []bool{false, true} {
				for _, subtract := range []bool{false, true} {
					all = append(all, Comparator{Facing: facing, Powered: powered, OutputLit: lit, Subtract: subtract})
				}
			}
		}
	}
	return
}
