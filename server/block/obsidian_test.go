package block

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block/customblock"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

// Geyser's obsidian is obsidian in the palettes that advertise it, and still encodes as Geyser's own block.
func TestObsidian_GeyserNetworkPalette(t *testing.T) {
	plain, err := world.NewNetworkBlockRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := plain.StateToRuntimeID("geyser_custom:obsidian", nil); ok {
		t.Fatal("palette holds Geyser's obsidian without advertising it")
	}

	geyser, err := world.NewNetworkBlockRegistry([]protocol.BlockEntry{
		{Name: "geyser_custom:obsidian"}, {Name: "geyser_custom:crying_obsidian"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := world.MarshalBlockRegistry(geyser)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := world.UnmarshalBlockRegistry(data)
	if err != nil {
		t.Fatal(err)
	}
	for name, registry := range map[string]world.BlockRegistry{"network": geyser, "snapshot": restored} {
		for state, want := range map[string]Obsidian{
			"minecraft:obsidian":            {},
			"minecraft:crying_obsidian":     {Crying: true},
			"geyser_custom:obsidian":        {Geyser: true},
			"geyser_custom:crying_obsidian": {Geyser: true, Crying: true},
		} {
			rid, ok := registry.StateToRuntimeID(state, nil)
			if !ok {
				t.Fatalf("%s: %s missing", name, state)
			}
			b, _ := registry.BlockByRuntimeID(rid)
			if b != want {
				t.Errorf("%s: %s decoded as %#v, want %#v", name, state, b, want)
			}
			if got := registry.BlockRuntimeID(want); got != rid {
				t.Errorf("%s: %s encoded as runtime ID %d, want %d", name, state, got, rid)
			}
		}
	}
}

// A server's own block of the same name that has properties keeps the states the server advertises.
func TestObsidian_GeyserNetworkPaletteWithProperties(t *testing.T) {
	registry, err := world.NewNetworkBlockRegistry([]protocol.BlockEntry{{
		Name: "geyser_custom:obsidian",
		Properties: map[string]any{"properties": []any{
			map[string]any{"name": "geyser_custom:kind", "enum": []any{"", "cracked"}},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"", "cracked"} {
		b, ok := registry.BlockByName("geyser_custom:obsidian", map[string]any{"geyser_custom:kind": kind})
		if !ok {
			t.Fatalf("kind %q missing", kind)
		}
		if _, properties := b.EncodeBlock(); properties["geyser_custom:kind"] != kind {
			t.Errorf("kind %q encoded with properties %v", kind, properties)
		}
	}
}

// serverObsidian is a server's own block that has the name of Geyser's obsidian.
type serverObsidian struct{ Obsidian }

var hashServerObsidian = NextHash()

func (serverObsidian) EncodeBlock() (string, map[string]any) { return "geyser_custom:obsidian", nil }
func (serverObsidian) Hash() (uint64, uint64)                { return hashServerObsidian, 0 }
func (serverObsidian) Properties() customblock.Properties    { return customblock.Properties{Cube: true} }

// A block registered under the name of Geyser's obsidian keeps its own implementation.
func TestObsidian_GeyserKeepsRegisteredBlock(t *testing.T) {
	local := world.NewBlockRegistry().(*world.BasicBlockRegistry)
	local.RegisterBlock(serverObsidian{})
	local.Finalize()

	original := world.DefaultBlockRegistry
	world.DefaultBlockRegistry = local
	t.Cleanup(func() { world.DefaultBlockRegistry = original })
	network, err := world.NewNetworkBlockRegistry([]protocol.BlockEntry{{Name: "geyser_custom:obsidian"}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := world.MarshalBlockRegistry(network)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := world.UnmarshalBlockRegistry(data)
	if err != nil {
		t.Fatal(err)
	}
	for name, registry := range map[string]world.BlockRegistry{"local": local, "network": network, "snapshot": restored} {
		b, ok := registry.BlockByName("geyser_custom:obsidian", nil)
		if !ok || b != (serverObsidian{}) {
			t.Errorf("%s: decoded as %#v, want the registered block", name, b)
			continue
		}
		if got, _ := registry.BlockByRuntimeID(registry.BlockRuntimeID(serverObsidian{})); got != b {
			t.Errorf("%s: runtime ID of the registered block decoded as %#v", name, got)
		}
	}
}

// Geyser's crying obsidian defines no light emission, and both of its blocks drop the vanilla block.
func TestObsidian_GeyserLightAndDrops(t *testing.T) {
	for _, crying := range []bool{false, true} {
		geyser, vanilla := Obsidian{Crying: crying, Geyser: true}, Obsidian{Crying: crying}
		if light := geyser.LightEmissionLevel(); light != 0 {
			t.Errorf("crying %t: light level = %d, want 0", crying, light)
		}
		drops := geyser.BreakInfo().Drops(item.ToolNone{}, nil)
		if len(drops) != 1 || drops[0].Item() != vanilla {
			t.Errorf("crying %t: drops = %v, want the vanilla block", crying, drops)
		}
	}
	if light := (Obsidian{Crying: true}).LightEmissionLevel(); light != 10 {
		t.Errorf("vanilla crying obsidian light level = %d, want 10", light)
	}
}
