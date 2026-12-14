package block

import (
	"math"
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/block/cube/trace"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

func TestBlock_PlanPlacementReachAndTerrain(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{0.5, 64, 2.5}, EyeHeight: 1.62}
	cases := []struct {
		name   string
		edit   func(*placementTestSource, *PlacementPlanOptions)
		placed bool
	}{
		{name: "reachable", placed: true},
		{name: "occupied target", edit: func(src *placementTestSource, _ *PlacementPlanOptions) { src.blocks[target] = Stone{} }},
		{name: "unknown target", edit: func(src *placementTestSource, _ *PlacementPlanOptions) { src.unknown[target] = true }},
		{name: "unknown support", edit: func(src *placementTestSource, _ *PlacementPlanOptions) {
			src.unknown[target.Side(cube.FaceDown)] = true
		}},
		{name: "no support", edit: func(src *placementTestSource, _ *PlacementPlanOptions) {
			delete(src.blocks, target.Side(cube.FaceDown))
		}},
		{name: "interactive support", edit: func(src *placementTestSource, _ *PlacementPlanOptions) {
			src.blocks[target.Side(cube.FaceDown)] = NewChest()
		}},
		{name: "replaceable support", edit: func(src *placementTestSource, _ *PlacementPlanOptions) {
			src.blocks[target.Side(cube.FaceDown)] = ShortGrass{}
		}},
		{name: "blocked view", edit: func(src *placementTestSource, _ *PlacementPlanOptions) { src.blocks[cube.Pos{0, 64, 1}] = Stone{} }},
		{name: "unknown view", edit: func(src *placementTestSource, _ *PlacementPlanOptions) { src.unknown[cube.Pos{0, 64, 1}] = true }},
		{name: "too far", edit: func(_ *placementTestSource, opts *PlacementPlanOptions) { opts.Reach = 1 }},
		{name: "invalid reach", edit: func(_ *placementTestSource, opts *PlacementPlanOptions) { opts.Reach = math.Inf(1) }},
		{name: "caller reservation", edit: func(_ *placementTestSource, opts *PlacementPlanOptions) {
			opts.Accept = func([]PredictedBlockChange) bool { return false }
		}},
		{name: "no permitted face", edit: func(_ *placementTestSource, opts *PlacementPlanOptions) { opts.Faces = []cube.Face{} }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
			opts := PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceUp}}
			if test.edit != nil {
				test.edit(src, &opts)
			}
			plan, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, opts)
			if placed != test.placed {
				t.Fatalf("placed = %v, want %v; plan=%#v", placed, test.placed, plan)
			}
			if placed {
				if plan.Clicked != target.Side(cube.FaceDown) || plan.Face != cube.FaceUp {
					t.Fatalf("click = %v/%v, want support below/up", plan.Clicked, plan.Face)
				}
				assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: Stone{}})
			}
		})
	}
}

func TestBlock_PlanPlacementRejectsNonFiniteEye(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
	user := PlacementPose{Position: mgl64.Vec3{math.NaN(), 64, 2.5}, EyeHeight: 1.62}
	if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, PlacementPlanOptions{Reach: 5}); placed {
		t.Fatal("planned from a non-finite eye")
	}
}

func TestBlock_PlanPlacementExactStatesAndYaw(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{2.5, 64, 2.5}, EyeHeight: 1.62, Rotation: cube.Rotation{0, 0}}
	opts := PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceEast}}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceWest): Stone{}})
	for _, top := range []bool{false, true} {
		t.Run(map[bool]string{false: "bottom slab", true: "top slab"}[top], func(t *testing.T) {
			required := Slab{Block: Stone{}, Top: top}
			plan, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, required, Slab{Block: Stone{}}, opts)
			if !placed {
				t.Fatal("no exact slab plan")
			}
			assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: required})
		})
	}
	if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Cobblestone{}, Stone{}, opts); placed {
		t.Fatal("accepted a material producing the wrong state")
	}
	opts.Faces = []cube.Face{cube.FaceUp}
	src = newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
	// The aim toward the support's top face from the north-east sets the stair facing.
	aimed := cube.Rotation{135, 0}.Direction()
	stairs := Stairs{Block: Stone{}, Facing: aimed}
	plan, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, stairs, Stairs{Block: Stone{}}, opts)
	if !placed || plan.Rotation.Direction() != aimed {
		t.Fatalf("no aimed-yaw stair plan: %v %v", placed, plan.Rotation)
	}
	if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stairs{Block: Stone{}, Facing: aimed.Opposite()}, Stairs{Block: Stone{}}, opts); placed {
		t.Fatal("accepted a stair facing away from the aim")
	}
	opts.RequireYawInvariant = true
	if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, stairs, Stairs{Block: Stone{}}, opts); placed {
		t.Fatal("accepted a stair whose state changes with yaw")
	}
	if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, opts); !placed {
		t.Fatal("rejected yaw-invariant stone")
	}
}

func TestBlock_PlanPlacementDerivesNeighbourState(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{2.5, 64, 2.5}, EyeHeight: 1.62}
	opts := PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceUp}}
	facing := cube.Rotation{135, 0}.Direction()
	// The stair in front of the target turns it into an outer corner.
	front := Stairs{Block: Stone{}, Facing: facing.RotateRight()}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{
		target.Side(cube.FaceDown): Stone{},
		target.Side(facing.Face()): front,
	})
	placed := Stairs{Block: Stone{}, Facing: facing, Corner: OuterRightStairsCorner()}
	for _, corner := range StairsCorners() {
		required := Stairs{Block: Stone{}, Facing: facing, Corner: corner}
		plan, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, required, Stairs{Block: Stone{}}, opts)
		if !ok {
			t.Fatalf("no plan for a %v stair, whose corner its neighbours decide", corner)
		}
		assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: placed})
	}
	if _, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stairs{Block: Stone{}, Facing: facing.Opposite()}, Stairs{Block: Stone{}}, opts); ok {
		t.Fatal("derived state relaxed the stair's facing")
	}
	expected := func(pos cube.Pos) (world.Block, bool) { return Stairs{Block: Stone{}, Facing: facing}, pos == target }
	opts.Expected = expected
	if _, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stairs{Block: Stone{}, Facing: facing}, Stairs{Block: Stone{}}, opts); !ok {
		t.Fatal("an expected stair did not derive its corner")
	}
}

func TestBlock_PlanItemUseTillsWithAHoe(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{2.5, 64, 2.5}, EyeHeight: 1.62}
	opts := PlacementPlanOptions{Reach: 5}
	hoe := item.Hoe{Tier: item.ToolTierIron}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target: Dirt{}})
	// Moisture comes from nearby water after tilling, so a wanted moisture is not compared.
	plan, ok := PlanItemUse(src, world.DefaultBlockRegistry, user, target, Farmland{Hydration: 7}, hoe, opts)
	if !ok || plan.Clicked != target || plan.Face != cube.FaceUp {
		t.Fatalf("hoe plan = %+v, %v; want a click on the dirt's top face", plan, ok)
	}
	assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: Farmland{}})
	if !TillsInto(world.DefaultBlockRegistry, src, target, Dirt{}, Farmland{Hydration: 7}) || TillsInto(world.DefaultBlockRegistry, src, target, Stone{}, Farmland{}) {
		t.Fatal("TillsInto disagrees with the hoe")
	}
	if _, ok := PlanItemUse(src, world.DefaultBlockRegistry, user, target, Dirt{Coarse: true}, hoe, opts); ok {
		t.Fatal("planned a hoe use for a block tilling cannot make")
	}
	covered := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target: Dirt{}, target.Side(cube.FaceUp): Stone{}})
	if _, ok := PlanItemUse(covered, world.DefaultBlockRegistry, user, target, Farmland{}, hoe, opts); ok || TillsInto(world.DefaultBlockRegistry, covered, target, Dirt{}, Farmland{}) {
		t.Fatal("tilled dirt with a block above it")
	}
}

// State a block changes on its own, such as a plant's age or a wire's power,
// never decides whether it was built as wanted; what a click chooses does.
func TestBlock_MatchesBuiltStateIgnoresOnlyAmbientState(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	src := newPlacementTestSource(world.Overworld, nil)
	pos := cube.Pos{0, 64, 0}
	for _, test := range []struct {
		name           string
		wanted, actual world.Block
		match          bool
	}{
		{name: "kelp age", wanted: Kelp{Age: 0}, actual: Kelp{Age: 17}, match: true},
		{name: "cocoa age", wanted: CocoaBean{Facing: cube.North}, actual: CocoaBean{Facing: cube.North, Age: 2}, match: true},
		{name: "cocoa facing", wanted: CocoaBean{Facing: cube.North}, actual: CocoaBean{Facing: cube.South, Age: 2}},
		{name: "berry bush age", wanted: SweetBerryBush{}, actual: SweetBerryBush{Age: 3}, match: true},
		{name: "wire power", wanted: RedstoneWire{Power: 15}, actual: RedstoneWire{}.DeriveState(pos, src), match: true},
		{name: "repeater power", wanted: Repeater{Delay: 1}, actual: Repeater{Delay: 1, Powered: true}, match: true},
		{name: "repeater delay", wanted: Repeater{Delay: 1}, actual: Repeater{Delay: 2}},
		{name: "comparator power", wanted: Comparator{}, actual: Comparator{Powered: true, OutputLit: true}, match: true},
		{name: "comparator mode", wanted: Comparator{}, actual: Comparator{Subtract: true}},
		{name: "observer power", wanted: Observer{Facing: cube.FaceUp}, actual: Observer{Facing: cube.FaceUp, Powered: true}, match: true},
		{name: "dispenser trigger", wanted: Dispenser{}, actual: Dispenser{Triggered: true}, match: true},
		{name: "dispenser facing", wanted: Dispenser{}, actual: Dispenser{Facing: cube.FaceUp}},
		{name: "Geyser's obsidian", wanted: Obsidian{}, actual: Obsidian{Geyser: true}, match: true},
		{name: "Geyser's crying obsidian", wanted: Obsidian{}, actual: Obsidian{Geyser: true, Crying: true}},
		{name: "other block", wanted: Kelp{}, actual: SweetBerryBush{}},
		{name: "nil wanted", actual: Kelp{}},
		{name: "nil actual", wanted: Kelp{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := world.MatchesBuiltState(world.DefaultBlockRegistry, src, pos, test.wanted, test.actual); got != test.match {
				t.Fatalf("MatchesBuiltState = %v, want %v", got, test.match)
			}
		})
	}
	if TillsInto(world.DefaultBlockRegistry, src, pos, Dirt{}, nil) {
		t.Fatal("dirt tills into nothing")
	}
}

func TestBlock_PlanPlacementLeavesGrowthToTheWorld(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 65, 0}
	user := PlacementPose{Position: mgl64.Vec3{2.5, 64, 2.5}, EyeHeight: 1.62}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Farmland{}})
	opts := PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceUp}}
	plan, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, WheatSeeds{crop: crop{Growth: 7}}, WheatSeeds{}, opts)
	if !ok {
		t.Fatal("no seed plan for a grown wheat the crop grows into")
	}
	assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: WheatSeeds{}})
	if _, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Carrot{crop: crop{Growth: 7}}, WheatSeeds{}, opts); ok {
		t.Fatal("growth relaxed the kind of crop")
	}
}

func TestBlock_PlanPlacementDerivesPlacedFenceConnections(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{2.5, 64, 2.5}, EyeHeight: 1.62}
	fence := WoodFence{Wood: OakWood()}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{
		target.Side(cube.FaceDown): Stone{},
		target.Side(cube.FaceEast): fence,
	})
	plan, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, fence, fence, PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceUp}})
	if !ok {
		t.Fatal("no plan for a fence beside a fence")
	}
	connected := fence
	connected.Connections = Connections{east: true}
	assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: connected})
}

func TestBlock_PlanPlacementFreeAim(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	// A wall top above the eye: its top face cannot be seen from the ground.
	wall := cube.Pos{0, 66, 0}
	target := wall.Side(cube.FaceUp)
	user := PlacementPose{Position: mgl64.Vec3{0.5, 64, 2.5}, EyeHeight: 1.62}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{wall: Stone{}, wall.Side(cube.FaceDown): Stone{}, wall.Side(cube.FaceDown).Side(cube.FaceDown): Stone{}})
	opts := PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceUp}}
	if _, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, opts); ok {
		t.Fatal("planned a click on a face the eye cannot see")
	}
	opts.FreeAim = true
	plan, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, opts)
	if !ok || plan.Clicked != wall || plan.Face != cube.FaceUp {
		t.Fatalf("blind plan = %+v, %v; want the wall's top face", plan, ok)
	}
	assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: Stone{}})
	// A stair facing away from the click still plans, facing the way it needs.
	for _, facing := range []cube.Direction{cube.North, cube.East, cube.South, cube.West} {
		plan, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stairs{Block: Stone{}, Facing: facing}, Stairs{Block: Stone{}}, opts)
		if !ok || plan.Rotation.Direction() != facing {
			t.Fatalf("free-aim %v stair plan = %+v, %v", facing, plan.Rotation, ok)
		}
	}
	// A block with nothing beside it still has nothing to click: servers refuse clicks on air.
	if _, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, cube.Pos{3, 67, 0}, Stone{}, Stone{}, PlacementPlanOptions{Reach: 5, FreeAim: true}); ok {
		t.Fatal("planned a block with nothing to click")
	} // An aimed click may land elsewhere on a support's model than the sample
	// it aimed at, such as a fence's narrow post: a top slab still plans from
	// the sample the free-aim pass clicks exactly.
	post := cube.Pos{0, 64, 0}
	slab := post.Side(cube.FaceEast)
	fenced := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{post: WoodFence{Wood: OakWood()}})
	viewer := PlacementPose{Position: mgl64.Vec3{2.5, 64.5, 0.5}, EyeHeight: 1.62}
	top := Slab{Block: Planks{Wood: OakWood()}, Top: true}
	if _, ok := PlanPlacement(fenced, world.DefaultBlockRegistry, viewer, slab, top, Slab{Block: Planks{Wood: OakWood()}}, PlacementPlanOptions{Reach: 5, FreeAim: true, Faces: []cube.Face{cube.FaceEast}}); !ok {
		t.Fatal("no free-aim plan for a top slab against a fence post")
	}
	// An aimed click a rounding off a face's centre sends a different offset
	// than the centre itself, and a slab picks its half from it: both clicks
	// are tried, so a bottom slab plans at the centre and a top slab from a
	// hit that rounded above it, here with the upper sample out of reach.
	stone := cube.Pos{0, 64, 0}
	bottom := Slab{Block: Planks{Wood: OakWood()}}
	lone := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{stone: Stone{}})
	for _, test := range []struct {
		eye  mgl64.Vec3
		slab Slab
	}{
		{eye: mgl64.Vec3{1.15, 69.44, 0.5}, slab: bottom},
		{eye: mgl64.Vec3{1.15, 59.55, 0.5}, slab: Slab{Block: Planks{Wood: OakWood()}, Top: true}},
	} {
		pose := PlacementPose{Position: test.eye.Sub(mgl64.Vec3{0, 1.62, 0}), EyeHeight: 1.62}
		for _, freeAim := range []bool{false, true} {
			if _, ok := PlanPlacement(lone, world.DefaultBlockRegistry, pose, stone.Side(cube.FaceEast), test.slab, bottom, PlacementPlanOptions{Reach: 5, FreeAim: freeAim, Faces: []cube.Face{cube.FaceEast}}); !ok {
				t.Fatalf("no plan for top=%v from %v (free aim %v)", test.slab.Top, test.eye, freeAim)
			}
		}
	}
	// Free aim never reads a missing source.
	if _, ok := PlanPlacement(nil, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, PlacementPlanOptions{Reach: 5, FreeAim: true}); ok {
		t.Fatal("planned without a source")
	}
}

func TestBlock_PlanUsePlacementEmptiesABucket(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{2.5, 64, 2.5}, EyeHeight: 1.62}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
	water := Water{Still: true, Depth: 8}
	bucket := item.Bucket{Content: item.LiquidBucketContent(water)}
	plan, ok := PlanUsePlacement(src, world.DefaultBlockRegistry, user, target, water, bucket, PlacementPlanOptions{Reach: 5})
	if !ok || plan.Clicked != target.Side(cube.FaceDown) {
		t.Fatalf("bucket plan = %+v, %v; want a click on the block below", plan, ok)
	}
	// The server's bucket leaves a flowing source, which the world settles.
	if len(plan.Changes) != 1 || plan.Changes[0].Pos != target || !world.MatchesBuiltState(world.DefaultBlockRegistry, src, target, water, plan.Changes[0].Block) {
		t.Fatalf("bucket writes %+v, want water at the target", plan.Changes)
	}
	if _, ok := PlanUsePlacement(src, world.DefaultBlockRegistry, user, target, Lava{Still: true, Depth: 8}, bucket, PlacementPlanOptions{Reach: 5}); ok {
		t.Fatal("a water bucket planned lava")
	}
	nether := newPlacementTestSource(world.Nether, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Netherrack{}})
	if _, ok := PlanUsePlacement(nether, world.DefaultBlockRegistry, user, target, water, bucket, PlacementPlanOptions{Reach: 5}); ok {
		t.Fatal("planned water in the Nether, where it evaporates")
	}
}

func TestBlock_PlanScaffoldStartsASidewaysRow(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 65, 0}
	user := PlacementPose{Position: mgl64.Vec3{2.5, 65, 2.5}, EyeHeight: 1.62}
	ground := map[cube.Pos]world.Block{}
	for x := -3; x <= 3; x++ {
		for z := -3; z <= 3; z++ {
			ground[cube.Pos{x, 64, z}] = Stone{}
		}
	}
	src := newPlacementTestSource(world.Overworld, ground)
	log := Log{Wood: OakWood(), Axis: cube.Z}
	// The row along Z is in the build; the cells beside it are not.
	row := func(pos cube.Pos) (world.Block, bool) { return log, pos.X() == 0 && pos.Y() == 65 }
	opts := PlacementPlanOptions{Reach: 5, FreeAim: true, Expected: row}
	if _, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, log, Log{Wood: OakWood()}, opts); ok {
		t.Fatal("planned a sideways log with nothing along its axis")
	}
	if _, _, ok := PlanScaffold(src, world.DefaultBlockRegistry, user, target, log, Log{Wood: OakWood()}, Dirt{}, nil, opts); ok {
		t.Fatal("a scaffold beside the log cannot set its axis, and along it lies the build")
	}
	// Outside the build the row's ends take a scaffold.
	end := func(pos cube.Pos) (world.Block, bool) { return log, pos == target }
	opts.Expected = end
	cell, plan, ok := PlanScaffold(src, world.DefaultBlockRegistry, user, target, log, Log{Wood: OakWood()}, Dirt{}, nil, opts)
	if !ok || cell.X() != 0 || cell.Y() != 65 || plan.Changes[0].Pos != cell {
		t.Fatalf("scaffold = %v, %+v, %v; want one along the log's axis", cell, plan, ok)
	}
	if _, _, ok := PlanScaffold(src, world.DefaultBlockRegistry, user, target, log, Log{Wood: OakWood()}, Dirt{}, func(cube.Pos) bool { return false }, opts); ok {
		t.Fatal("placed a scaffold where none is allowed")
	}
	// A scaffold that falls would leave before the click it supports; a stable
	// one in the same cell plans.
	hanging := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}, {1, 65, 1}: Stone{}})
	only := func(cell cube.Pos) bool { return cell == cube.Pos{0, 65, 1} }
	if cell, _, ok := PlanScaffold(hanging, world.DefaultBlockRegistry, user, target, log, Log{Wood: OakWood()}, Sand{}, only, opts); ok {
		t.Fatalf("sand scaffold at %v over air", cell)
	}
	if _, _, ok := PlanScaffold(hanging, world.DefaultBlockRegistry, user, target, log, Log{Wood: OakWood()}, Dirt{}, only, opts); !ok {
		t.Fatal("no dirt scaffold in the same cell")
	}
	// Sand rests on a bottom slab, which it cannot replace.
	slabbed := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}, {1, 65, 1}: Stone{}, {0, 64, 1}: Slab{Block: Stone{}}})
	if _, _, ok := PlanScaffold(slabbed, world.DefaultBlockRegistry, user, target, log, Log{Wood: OakWood()}, Sand{}, only, opts); !ok {
		t.Fatal("no sand scaffold resting on a slab")
	}
	// A block whose neighbour update rewrites it once the scaffold goes still
	// stands while the result matches, such as a fence dropping its arm.
	fence := WoodFence{Wood: OakWood()}
	corner := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{{1, 64, 0}: Stone{}})
	opts.Expected = func(pos cube.Pos) (world.Block, bool) { return fence, pos == target }
	if cell, _, ok := PlanScaffold(corner, world.DefaultBlockRegistry, user, target, fence, fence, Dirt{}, func(cell cube.Pos) bool { return cell == cube.Pos{1, 65, 0} }, opts); !ok || cell != (cube.Pos{1, 65, 0}) {
		t.Fatalf("fence scaffold = %v, %v; want one on the stone beside it", cell, ok)
	}
	// A block a scaffold holds up falls or breaks once it is removed.
	above := target.Side(cube.FaceUp)
	for _, held := range []world.Block{Sand{}, Torch{Facing: cube.FaceDown, Type: NormalFire()}} {
		opts.Expected = func(pos cube.Pos) (world.Block, bool) { return held, pos == above }
		if cell, _, ok := PlanScaffold(src, world.DefaultBlockRegistry, user, above, held, held, Dirt{}, nil, opts); ok {
			t.Fatalf("scaffold at %v holds up %T", cell, held)
		}
	}
}

func TestBlock_PlanPlacementActorRules(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{0.5, 64, 2.5}, EyeHeight: 1.62}
	for _, test := range []struct {
		name   string
		typ    world.EntityType
		placed bool
	}{
		{name: "solid", typ: placementTestEntityType{name: "minecraft:player"}},
		{name: "unregistered"},
		{name: "passable", typ: placementTestPassableType{placementTestEntityType{name: "minecraft:item"}}, placed: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
			opts := PlacementPlanOptions{
				Reach:  5,
				Actors: []world.PlacementActor{{Type: test.typ, Bounds: cube.Box(0.1, 64, 0.1, 0.9, 65.8, 0.9)}},
			}
			if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, opts); placed != test.placed {
				t.Fatalf("placed = %v, want %v", placed, test.placed)
			}
		})
	}
}

func TestBlock_PlanPlacementPreservesIgnoreBBox(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{0.5, 64, -2.5}, EyeHeight: 1.62, Rotation: cube.Rotation{0, 0}}
	bed := Bed{Colour: item.ColourWhite(), Facing: user.Rotation.Direction()}
	headPos := target.Side(bed.Facing.Face())
	head := bed
	head.Head = true
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{
		target.Side(cube.FaceDown):  Stone{},
		headPos.Side(cube.FaceDown): Stone{},
	})
	opts := PlacementPlanOptions{
		Reach: 5, Faces: []cube.Face{cube.FaceUp},
		Actors: []world.PlacementActor{{Type: placementTestEntityType{name: "minecraft:player"}, Bounds: cube.Box(0.1, 64, 0.1, 0.9, 65.8, 0.9)}},
		Expected: func(pos cube.Pos) (world.Block, bool) {
			switch pos {
			case target:
				return bed, true
			case headPos:
				return head, true
			}
			return nil, false
		},
	}
	plan, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, bed, bed, opts)
	if !placed {
		t.Fatal("canonical bed IgnoreBBox was lost")
	}
	assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: headPos, Block: head}, PredictedBlockChange{Pos: target, Block: bed})
}

func TestBlock_PlanPlacementRejectsPartialMultiBlock(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	upper := target.Side(cube.FaceUp)
	user := PlacementPose{Position: mgl64.Vec3{0.5, 64, 2.5}, EyeHeight: 1.62}
	for _, test := range []struct {
		name   string
		edit   func(*placementTestSource, *PlacementPlanOptions)
		placed bool
	}{
		{name: "both cells allowed", placed: true},
		{name: "missing upper expectation", edit: func(_ *placementTestSource, opts *PlacementPlanOptions) {
			opts.Expected = func(pos cube.Pos) (world.Block, bool) { return Stone{}, pos == target }
		}},
		{name: "unloaded upper", edit: func(src *placementTestSource, _ *PlacementPlanOptions) { src.unknown[upper] = true }},
		{name: "actor blocks only upper", edit: func(_ *placementTestSource, opts *PlacementPlanOptions) {
			opts.Actors = []world.PlacementActor{{Type: placementTestEntityType{name: "minecraft:player"}, Bounds: cube.Box(0.1, 65.1, 0.1, 0.9, 66.8, 0.9)}}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
			opts := PlacementPlanOptions{
				Reach: 5, Faces: []cube.Face{cube.FaceUp},
				Expected: func(pos cube.Pos) (world.Block, bool) { return Stone{}, pos == target || pos == upper },
			}
			if test.edit != nil {
				test.edit(src, &opts)
			}
			plan, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, placementTestTwoBlocks{}, opts)
			if placed != test.placed {
				t.Fatalf("placed = %v, want %v; changes=%#v", placed, test.placed, plan.Changes)
			}
			if placed {
				assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: Stone{}}, PredictedBlockChange{Pos: upper, Block: Stone{}})
			}
		})
	}
}

// placementTestTwoBlocks exercises an item whose second PlaceBlock call can
// fail independently of the first, with solid collision boxes in both cells.
type placementTestTwoBlocks struct{ Stone }

// UseOnBlock places two solid cells through the canonical user's admission.
func (placementTestTwoBlocks) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, _ *world.Tx, user item.User, ctx *item.UseContext) bool {
	target := pos.Side(face)
	placer := user.(Placer)
	placer.PlaceBlock(target, Stone{}, ctx)
	placer.PlaceBlock(target.Side(cube.FaceUp), Stone{}, ctx)
	return ctx.CountSub > 0
}

func TestBlock_NormaliseLayerBlock(t *testing.T) {
	for _, test := range []struct {
		name  string
		block world.Block
		layer uint8
		want  world.Block
		valid bool
	}{
		{name: "nil primary", want: Air{}, valid: true},
		{name: "solid primary", block: Stone{}, want: Stone{}, valid: true},
		{name: "nil secondary", layer: 1, want: Air{}, valid: true},
		{name: "air secondary", block: Air{}, layer: 1, want: Air{}, valid: true},
		{name: "water secondary", block: Water{Depth: 8}, layer: 1, want: Water{Depth: 8}, valid: true},
		{name: "lava secondary", block: Lava{Depth: 8}, layer: 1, want: Lava{Depth: 8}, valid: true},
		{name: "solid secondary", block: Stone{}, layer: 1},
		{name: "unknown layer", block: Stone{}, layer: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, valid := NormaliseLayerBlock(test.block, test.layer)
			if got != test.want || valid != test.valid {
				t.Fatalf("normalised = %#v, %v; want %#v, %v", got, valid, test.want, test.valid)
			}
		})
	}
}

func TestBlock_PlanPlacementRotationAimsAtClick(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	clicked := target.Side(cube.FaceWest)
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{clicked: Stone{}})
	user := PlacementPose{Position: mgl64.Vec3{2.3, 64, .7}, EyeHeight: 1.62}
	eye := user.Position.Add(mgl64.Vec3{0, user.EyeHeight, 0})
	for _, slab := range []Slab{{Block: Stone{}}, {Block: Stone{}, Top: true}} {
		plan, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, slab, Slab{Block: Stone{}}, PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceEast}})
		if !ok {
			t.Fatalf("no plan for %#v", slab)
		}
		for i, v := range append(plan.Offset[:], plan.Rotation[:]...) {
			if v != float64(float32(v)) {
				t.Fatalf("value %d=%v is not wire precision", i, v)
			}
		}
		hit, ok := trace.BlockIntercept(clicked, src, Stone{}, eye, eye.Add(plan.Rotation.Vec3().Mul(5)))
		if !ok || hit.Face() != cube.FaceEast || hit.Position().Sub(clicked.Vec3().Add(plan.Offset)).Len() > 1e-5 {
			t.Fatalf("facing %v does not reach click %v", plan.Rotation, plan.Offset)
		}
		assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: slab})
	}
	// An obstruction must not become a new click target for this placement.
	src.blocks[cube.Pos{1, 64, 0}] = Stone{}
	src.blocks[cube.Pos{1, 65, 0}] = Stone{}
	if _, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceEast}}); ok {
		t.Fatal("aim crossed obstructed terrain")
	}
}

func TestBlock_PlanPlacementReachUsesCellCentres(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	upper := target.Side(cube.FaceUp)
	for _, test := range []struct {
		name   string
		eye    mgl64.Vec3
		placed placementTestTwoBlocks
		reach  float64
		want   bool
	}{
		// The hit point (~4.001) and target centre (~3.501) are in reach, but
		// the clicked block's centre (~4.501) is not.
		{name: "clicked centre out of reach", eye: mgl64.Vec3{0.6, 68, 0.5}, reach: 4.2},
		{name: "clicked centre in reach", eye: mgl64.Vec3{0.6, 68, 0.5}, reach: 4.6, want: true},
		// The hit point (~4.005) and clicked centre (~4.061) are in reach, but
		// the second placed cell's centre (~4.206) is not.
		{name: "later cell out of reach", eye: mgl64.Vec3{4.5, 64.2, 0.5}, reach: 4.1},
		{name: "later cell in reach", eye: mgl64.Vec3{4.5, 64.2, 0.5}, reach: 4.3, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
			opts := PlacementPlanOptions{
				Reach: test.reach, Faces: []cube.Face{cube.FaceUp},
				Expected: func(pos cube.Pos) (world.Block, bool) { return Stone{}, pos == target || pos == upper },
			}
			plan, placed := PlanPlacement(src, world.DefaultBlockRegistry, PlacementPose{Position: test.eye}, target, Stone{}, test.placed, opts)
			if placed != test.want {
				t.Fatalf("placed = %v, want %v; changes=%#v", placed, test.want, plan.Changes)
			}
		})
	}
}

func TestBlock_PlanPlacementMergesExistingBlocks(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	user := PlacementPose{Position: mgl64.Vec3{0.5, 64, 2.5}, EyeHeight: 1.62}
	half, double := Slab{Block: Stone{}}, Slab{Block: Stone{}, Double: true}
	for _, test := range []struct {
		name     string
		current  world.Block
		required world.Block
		want     bool
	}{
		{name: "completes double slab", current: half, required: double, want: true},
		{name: "already satisfied", current: double, required: double},
		{name: "different slab type", current: Slab{Block: Cobblestone{}}, required: double},
	} {
		t.Run(test.name, func(t *testing.T) {
			// A bottom half slab covers its support's top face, so the merge
			// clicks the side of a neighbour.
			src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{
				target.Side(cube.FaceWest): Stone{},
				target:                     test.current,
			})
			plan, placed := PlanPlacement(src, world.DefaultBlockRegistry, user, target, test.required, half, PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceEast}})
			if placed != test.want {
				t.Fatalf("placed = %v, want %v; changes=%#v", placed, test.want, plan.Changes)
			}
			if placed {
				assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: double})
			}
		})
	}
}

func TestBlock_PlanPlacementStraightDown(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	src := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
	user := PlacementPose{Position: mgl64.Vec3{0.5, 65.5, 0.5}, EyeHeight: 1.62}
	plan, ok := PlanPlacement(src, world.DefaultBlockRegistry, user, target, Stone{}, Stone{}, PlacementPlanOptions{Reach: 5, Faces: []cube.Face{cube.FaceUp}})
	if !ok {
		t.Fatal("placement directly below the eye was not planned")
	}
	if plan.Rotation.Pitch() != 90 {
		t.Fatalf("pitch = %v, want 90", plan.Rotation.Pitch())
	}
	assertPlacementChanges(t, plan.Changes, PredictedBlockChange{Pos: target, Block: Stone{}})
}
