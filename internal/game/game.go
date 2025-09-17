package game

import rl "github.com/gen2brain/raylib-go/raylib"

func Start() error {
	rl.InitWindow(800, 450, "raylib [core] example - basic window")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	if err := gameLoop(); err != nil {
		return err
	}

	return nil
}

func gameLoop() error {
	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)
		rl.DrawText("Congrats! You created your first window!", 190, 200, 20, rl.LightGray)

		rl.EndDrawing()
	}

	return nil
}
