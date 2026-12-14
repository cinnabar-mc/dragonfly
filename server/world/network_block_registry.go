package world

import (
	"slices"
	"strings"

	sharedregistry "github.com/cinnabar-mc/protocolgen/generated/data/registry"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

// networkBlocks holds the implementations registered using RegisterNetworkBlock by name.
var networkBlocks = make(map[string]Block)

// RegisterNetworkBlock registers the implementation of a custom block that only exists in palettes advertising it,
// never in the default registry. It must be called during initialisation and panics if the block has properties.
func RegisterNetworkBlock(b Block) {
	name, properties := b.EncodeBlock()
	if len(properties) != 0 {
		panic("network block " + name + " has properties")
	}
	networkBlocks[name] = b
}

// NewNetworkBlockRegistry builds a finalized registry for a StartGame block palette.
// Vanilla data-driven blocks that need a definition participate only when advertised,
// while built-in vanilla blocks, including data-driven definitions that only add
// components to them, always participate. Advertised custom implementations are
// retained; other custom states come from the advertised definitions.
// The returned registry is independent of DefaultBlockRegistry.
func NewNetworkBlockRegistry(entries []protocol.BlockEntry) (BlockRegistry, error) {
	DefaultBlockRegistry.Finalize()
	registry := NewBlockRegistry().(*BasicBlockRegistry)
	implementations := make(map[string]CustomBlock)
	omitted := make(map[string]struct{}, len(DataDrivenBlocks()))
	for _, block := range DataDrivenBlocks() {
		if sharedregistry.DefinitionOnly(block.Name) {
			omitted[block.Name] = struct{}{}
		}
	}
	for _, block := range registry.blocks {
		name, _ := block.EncodeBlock()
		if !strings.HasPrefix(name, "minecraft:") {
			omitted[name] = struct{}{}
		}
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name, "minecraft:") {
			delete(omitted, entry.Name)
		}
		if block, ok := registry.customBlocks[entry.Name]; ok {
			implementations[entry.Name] = block
		}
	}
	clear(registry.customBlocks)
	for name := range omitted {
		delete(registry.blockProperties, name)
	}
	registry.blocks = slices.DeleteFunc(registry.blocks, func(block Block) bool {
		name, _ := block.EncodeBlock()
		_, skip := omitted[name]
		return skip
	})
	// Custom-state insertion uses this index before finalization rebuilds it.
	clear(registry.stateRuntimeIDs)
	for rid, block := range registry.blocks {
		name, properties := block.EncodeBlock()
		registry.stateRuntimeIDs[stateHash{name: name, properties: hashProperties(properties)}] = uint32(rid)
	}
	if err := AddCustomBlocks(registry, entries); err != nil {
		return nil, err
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	// Sort the advertised state space before attaching local implementation metadata.
	registry.sortForNetworkLocked()
	for rid, block := range registry.blocks {
		name, properties := block.EncodeBlock()
		if _, custom := implementations[name]; custom {
			if implementation, ok := DefaultBlockRegistry.BlockByName(name, properties); ok {
				registry.blocks[rid] = implementation
			}
		} else if state, unknown := block.(unknownBlock); unknown && len(state.Properties) == 0 {
			if implementation, ok := networkBlocks[state.Name]; ok {
				registry.blocks[rid] = implementation
			}
		}
	}
	registry.customBlocks = implementations
	registry.finalizeLocked()
	return registry, nil
}
