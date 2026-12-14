package item_test

import (
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/enchantment"
)

func TestCrossbow_ChargeDuration(t *testing.T) {
	for level, want := range []time.Duration{
		1250 * time.Millisecond, time.Second, 750 * time.Millisecond, 500 * time.Millisecond,
	} {
		stack := item.NewStack(item.Crossbow{}, 1)
		if level > 0 {
			stack = stack.WithEnchantments(item.NewEnchantment(enchantment.QuickCharge, level))
		}
		if got, gotLevel := (item.Crossbow{}).ChargeDuration(stack); got != want || gotLevel != level {
			t.Errorf("Quick Charge %d: ChargeDuration = %v, level %d; want %v, level %d", level, got, gotLevel, want, level)
		}
	}
}
