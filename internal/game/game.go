package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"polycommander/internal/engine"
)

const (
	windowWidth            = 1600
	windowHeight           = 900
	targetFPS              = 60
	simulationHertz        = 60.0
	maxFrameStep           = 0.25
	cameraMoveSpeed        = 35.0
	cameraZoomSpeed        = 60.0
	cameraYawSpeed         = 1.5
	cameraOrbitSensitivity = 0.005
	cameraMinHeight        = 10.0
	cameraMaxHeight        = 80.0
)

type state struct {
	cameraController *engine.CameraController
	viewCamera       rl.Camera3D
	elapsed          float32
	inputs           *engine.InputManager
	input            engine.InputState
}

func Start() error {
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(windowWidth, windowHeight, "Poly Commander - Development Build")
	defer rl.CloseWindow()

	gameState := newState()

	rl.SetTargetFPS(targetFPS)
	return run(gameState)
}

func newState() *state {
	controller := engine.NewCameraController(engine.CameraConfig{
		Position:         rl.NewVector3(0, 35, 35),
		Target:           rl.NewVector3(0, 0, 0),
		Up:               rl.NewVector3(0, 1, 0),
		Fovy:             45,
		MinHeight:        cameraMinHeight,
		MaxHeight:        cameraMaxHeight,
		MoveSpeed:        cameraMoveSpeed,
		ZoomSpeed:        cameraZoomSpeed,
		YawSpeed:         cameraYawSpeed,
		OrbitSensitivity: cameraOrbitSensitivity,
	})

	return &state{
		cameraController: controller,
		viewCamera:       controller.Camera(),
		inputs:           engine.NewInputManager(),
	}
}

func run(st *state) error {
	tick := float32(1.0 / simulationHertz)
	accumulator := float32(0)

	for !rl.WindowShouldClose() {
		frameTime := float32(math.Min(maxFrameStep, float64(rl.GetFrameTime())))
		accumulator += frameTime

		camera := st.cameraController.Camera()
		st.inputs.Update(frameTime, camera)
		st.input = st.inputs.State()
		st.viewCamera = st.cameraController.Update(st.input)

		handleInput(st)

		for accumulator >= tick {
			update(st, tick)
			accumulator -= tick
		}

		alpha := accumulator / tick
		render(st, alpha)
	}

	return nil
}

func handleInput(st *state) {
	// Placeholder for future gameplay input handling (selection, commands, UI).
}

func update(st *state, dt float32) {
	st.elapsed += dt
}

func render(st *state, alpha float32) {
	_ = alpha

	rl.BeginDrawing()
	rl.ClearBackground(rl.NewColor(20, 22, 34, 255))

	rl.BeginMode3D(st.viewCamera)
	rl.DrawGrid(40, 1.0)
	rl.EndMode3D()

	rl.DrawText("Poly Commander Development Loop", 20, 20, 20, rl.RayWhite)
	rl.DrawText("WASD/Arrow: Pan | Mouse Wheel: Zoom | Q/E or MMB: Rotate", 20, 48, 16, rl.Gray)
	rl.DrawFPS(windowWidth-120, 20)
	rl.EndDrawing()
}
