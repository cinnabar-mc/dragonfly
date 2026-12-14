package block

import (
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
)

func TestBlock_FreshBlockActorsEncodeTheirID(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	failed := make(map[string]bool)
	for _, b := range world.DefaultBlockRegistry.Blocks() {
		nbter, ok := b.(world.NBTer)
		if !ok {
			continue
		}
		actor, ok := b.(world.BlockActor)
		if !ok {
			continue
		}
		if got, _ := nbter.EncodeNBT()["id"].(string); got != actor.BlockActorID() && !failed[actor.BlockActorID()] {
			failed[actor.BlockActorID()] = true
			t.Errorf("%T fresh EncodeNBT id = %q, want %q", b, got, actor.BlockActorID())
		}
	}
}

func TestBlock_RedstoneActorItemsStackAfterSaving(t *testing.T) {
	for _, it := range []world.Item{Dispenser{}, Dropper{}, Piston{}, Piston{Sticky: true}, Comparator{}} {
		fresh := item.NewStack(it, 1)
		saved := item.ReadNBT(item.WriteNBT(fresh, true), nil)
		if !fresh.Comparable(saved) {
			t.Errorf("%T saved stack does not stack with a fresh one", it)
		}
	}
}
