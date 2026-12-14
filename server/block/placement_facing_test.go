package block

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

func TestBlock_PlanPlacementRedstoneFacing(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	below, beside := target.Side(cube.FaceDown), target.Side(cube.FaceWest)
	for _, test := range []struct {
		name    string
		feet    mgl64.Vec3
		blocks  []cube.Pos
		face    cube.Face
		towards cube.Face
	}{
		// The aim at the support's top face from the south looks north.
		{name: "south of the block", feet: mgl64.Vec3{0.5, 64, 3.5}, blocks: []cube.Pos{below}, face: cube.FaceUp, towards: cube.FaceSouth},
		{name: "east of the block", feet: mgl64.Vec3{3.5, 64, 0.5}, blocks: []cube.Pos{below}, face: cube.FaceUp, towards: cube.FaceEast},
		{name: "feet above the block", feet: mgl64.Vec3{1.5, 65, 0.5}, blocks: []cube.Pos{below, {1, 64, 0}}, face: cube.FaceUp, towards: cube.FaceUp},
		{name: "head below the block", feet: mgl64.Vec3{1.5, 62, 0.5}, blocks: []cube.Pos{beside}, face: cube.FaceEast, towards: cube.FaceDown},
		{name: "beside the block", feet: mgl64.Vec3{1.5, 63, 0.5}, blocks: []cube.Pos{beside}, face: cube.FaceEast, towards: cube.FaceEast},
	} {
		t.Run(test.name, func(t *testing.T) {
			blocks := make(map[cube.Pos]world.Block)
			for _, pos := range test.blocks {
				blocks[pos] = Stone{}
			}
			src := newPlacementTestSource(world.Overworld, blocks)
			pose := PlacementPose{Position: test.feet, EyeHeight: 1.62}
			opts := PlacementPlanOptions{Reach: 6, Faces: []cube.Face{test.face}}
			for _, want := range []struct{ placed, wrong, material world.Block }{
				{Dispenser{Facing: test.towards}, Dispenser{Facing: test.towards.Opposite()}, Dispenser{}},
				{Dropper{Facing: test.towards}, Dropper{Facing: test.towards.Opposite()}, Dropper{}},
				{Barrel{Facing: test.towards}, Barrel{Facing: test.towards.Opposite()}, Barrel{}},
				{Piston{Facing: test.towards}, Piston{Facing: test.towards.Opposite()}, Piston{}},
				{Piston{Facing: test.towards, Sticky: true}, Piston{Facing: test.towards}, Piston{Sticky: true}},
				{Observer{Facing: test.towards.Opposite()}, Observer{Facing: test.towards}, Observer{}},
			} {
				if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, pose, target, want.placed, want.material, opts); !placed {
					t.Errorf("did not place %#v", want.placed)
				}
				if _, placed := PlanPlacement(src, world.DefaultBlockRegistry, pose, target, want.wrong, want.material, opts); placed {
					t.Errorf("placed %#v", want.wrong)
				}
			}
		})
	}
}

func TestBlock_PlanPlacementDiodeFacingAndSupport(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	target := cube.Pos{0, 64, 0}
	// From the south the player looks north, so the signal runs north and
	// enters from the south.
	pose := PlacementPose{Position: mgl64.Vec3{0.5, 64, 3.5}, EyeHeight: 1.62}
	supported := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceDown): Stone{}})
	unsupported := newPlacementTestSource(world.Overworld, map[cube.Pos]world.Block{target.Side(cube.FaceWest): Stone{}})
	for _, test := range []struct {
		name          string
		placed, wrong world.Block
		material      world.Block
	}{
		{name: "repeater", placed: Repeater{Facing: cube.South}, wrong: Repeater{Facing: cube.North}, material: Repeater{}},
		{name: "comparator", placed: Comparator{Facing: cube.South}, wrong: Comparator{Facing: cube.North}, material: Comparator{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, placed := PlanPlacement(supported, world.DefaultBlockRegistry, pose, target, test.placed, test.material, PlacementPlanOptions{Reach: 6}); !placed {
				t.Fatal("did not place facing the player")
			}
			if _, placed := PlanPlacement(supported, world.DefaultBlockRegistry, pose, target, test.wrong, test.material, PlacementPlanOptions{Reach: 6}); placed {
				t.Fatal("placed facing away from the player")
			}
			if _, placed := PlanPlacement(unsupported, world.DefaultBlockRegistry, pose, target, test.placed, test.material, PlacementPlanOptions{Reach: 6, FreeAim: true}); placed {
				t.Fatal("placed without a block below")
			}
		})
	}
}
