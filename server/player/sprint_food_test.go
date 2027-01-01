package player_test

import (
	"math"
	"testing"

	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Sprinting is not gated on the food level: a player at or below the vanilla
// sprint floor still starts sprinting, and losing food while sprinting does
// not stop the sprint.
func TestSprintIgnoresFoodLevel(t *testing.T) {
	w := world.Config{Synchronous: true, Entities: entity.DefaultRegistry}.New()
	defer w.Close()

	task := w.Do(func(tx *world.Tx) {
		tx.World().SetDifficulty(world.DifficultyNormal)
		handle := world.EntitySpawnOpts{Position: mgl64.Vec3{0, 10, 0}}.New(player.Type, player.Config{Name: "tester", GameMode: world.GameModeSurvival})
		p := tx.AddEntity(handle).(*player.Player)

		for _, food := range []int{6, 0} {
			p.SetFood(food)
			base := p.Speed()
			p.StartSprinting()
			if !p.Sprinting() {
				t.Fatalf("food %d: player is not sprinting after StartSprinting", food)
			}
			if want := base * 1.3; math.Abs(p.Speed()-want) > 1e-9 {
				t.Fatalf("food %d: sprint speed = %v, want %v", food, p.Speed(), want)
			}
			p.StopSprinting()
		}

		p.SetFood(7)
		p.StartSprinting()
		p.Exhaust(100)
		if p.Food() > 6 {
			t.Fatalf("food = %d after exhaustion, want at most 6", p.Food())
		}
		if !p.Sprinting() {
			t.Fatal("sprint stopped after food dropped to 6 or below")
		}
	})
	if err := task.Err(); err != nil {
		t.Fatal(err)
	}
}
