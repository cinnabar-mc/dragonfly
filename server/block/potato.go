package block

import (
	"math/rand/v2"
	"time"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Potato is a crop that can be consumed raw or cooked to make baked potatoes.
type Potato struct {
	crop
}

// SmeltInfo ...
func (p Potato) SmeltInfo() item.SmeltInfo {
	return newFoodSmeltInfo(item.NewStack(item.BakedPotato{}, 1), 0.35)
}

// SameCrop ...
func (Potato) SameCrop(c Crop) bool {
	_, ok := c.(Potato)
	return ok
}

// AlwaysConsumable ...
func (p Potato) AlwaysConsumable() bool {
	return false
}

// ConsumeDuration ...
func (p Potato) ConsumeDuration() time.Duration {
	return item.DefaultConsumeDuration
}

// Consume ...
func (p Potato) Consume(_ *world.Tx, c item.Consumer) item.Stack {
	c.Saturate(1, 0.6)
	return item.Stack{}
}

// BoneMeal ...
func (p Potato) BoneMeal(pos cube.Pos, tx *world.Tx) item.BoneMealResult {
	if p.Growth == 7 {
		return item.BoneMealResultNone
	}
	p.Growth = min(p.Growth+rand.IntN(4)+2, 7)
	tx.SetBlock(pos, p, nil)
	return item.BoneMealResultSmall
}

// UseOnBlock ...
func (p Potato) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, tx *world.Tx, user item.User, ctx *item.UseContext) bool {
	pos, _, used := firstReplaceable(tx, pos, face, p)
	if !used {
		return false
	}

	if !p.SupportedBy(tx.Block(pos.Side(cube.FaceDown))) {
		return false
	}

	place(tx, pos, p, user, ctx)
	return placed(ctx)
}

// BreakInfo ...
func (p Potato) BreakInfo() BreakInfo {
	drops := []cropDrop{{item: p, count: func(enchantments []item.Enchantment) int {
		if p.Growth < 7 {
			return 1
		}
		fortune := fortuneLevel(enchantments)
		return rand.IntN(fortune+1) + 1 + fortuneBinomial(3+fortune)
	}}}
	if p.Growth >= 7 {
		drops = append(drops, cropDrop{item: item.PoisonousPotato{}, count: func([]item.Enchantment) int {
			if rand.Float64() < 0.02 {
				return 1
			}
			return 0
		}})
	}
	return cropBreakInfo(0, hoeEffective, drops...)
}

// CompostChance ...
func (Potato) CompostChance() float64 {
	return 0.65
}

// EncodeItem ...
func (p Potato) EncodeItem() (name string, meta int16) {
	return "minecraft:potato", 0
}

// RandomTick ...
func (p Potato) RandomTick(pos cube.Pos, tx *world.Tx, r *rand.Rand) {
	if tx.Light(pos) < 8 {
		breakBlock(p, pos, tx)
	} else if p.Growth < 7 && r.Float64() <= p.CalculateGrowthChance(pos, tx) {
		p.Growth++
		tx.SetBlock(pos, p, nil)
	}
}

// EncodeBlock ...
func (p Potato) EncodeBlock() (name string, properties map[string]any) {
	return "minecraft:potatoes", map[string]any{"growth": int32(p.Growth)}
}

// allPotato ...
func allPotato() (potato []world.Block) {
	for i := 0; i <= 7; i++ {
		potato = append(potato, Potato{crop{Growth: i}})
	}
	return
}

// WithAmbientState ...
func (p Potato) WithAmbientState(b world.Block) (world.Block, bool) {
	other, ok := b.(Potato)
	if !ok {
		return p, false
	}
	p.Growth = other.Growth
	return p, true
}
