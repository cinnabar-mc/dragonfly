package block

import (
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
)

// Obsidian is a dark purple block known for its high blast resistance and strength, most commonly found when
// water flows over lava.
type Obsidian struct {
	solid
	bassDrum
	// Crying specifies if the block is a crying obsidian block. If true, the block is blue and emits light.
	Crying bool
	// Geyser specifies if the block is Geyser's own obsidian, which it shows Bedrock players in place of vanilla
	// obsidian so that it takes as long to mine as it does on Java Edition. Only the network palettes of servers
	// behind Geyser have it. Unlike the vanilla block, Geyser's crying obsidian does not emit light.
	Geyser bool
}

// LightEmissionLevel ...
func (o Obsidian) LightEmissionLevel() uint8 {
	if o.Crying && !o.Geyser {
		return 10
	}
	return 0
}

// EncodeItem ...
func (o Obsidian) EncodeItem() (name string, meta int16) {
	if o.Crying {
		return "minecraft:crying_obsidian", 0
	}
	return "minecraft:obsidian", 0
}

// EncodeBlock ...
func (o Obsidian) EncodeBlock() (string, map[string]any) {
	switch {
	case o.Geyser && o.Crying:
		return "geyser_custom:crying_obsidian", nil
	case o.Geyser:
		return "geyser_custom:obsidian", nil
	case o.Crying:
		return "minecraft:crying_obsidian", nil
	}
	return "minecraft:obsidian", nil
}

// WithAmbientState copies whether other is Geyser's own obsidian, which the server decides rather than the player
// who places it.
func (o Obsidian) WithAmbientState(other world.Block) (world.Block, bool) {
	b, ok := other.(Obsidian)
	o.Geyser = b.Geyser
	return o, ok
}

// Frame returns true if the block can form part of a nether portal frame in the dimension passed. Crying obsidian
// cannot be used as a frame block.
func (o Obsidian) Frame(dimension world.Dimension) bool {
	return dimension == world.Nether && !o.Crying
}

// SupportsEndCrystal returns whether an End crystal may be placed on the obsidian.
func (o Obsidian) SupportsEndCrystal() bool {
	return !o.Crying
}

// BreakInfo ...
func (o Obsidian) BreakInfo() BreakInfo {
	hardness := 35.0
	if o.Geyser {
		hardness = 50
	}
	return newBreakInfo(hardness, func(t item.Tool) bool {
		return t.ToolType() == item.TypePickaxe && t.HarvestLevel() >= item.ToolTierDiamond.HarvestLevel
	}, pickaxeEffective, oneOf(Obsidian{Crying: o.Crying})).withBlastResistance(1200)
}
