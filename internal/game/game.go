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

// state groups the data the loop advances each tick.
type state struct {
	camera  rl.Camera3D
	elapsed float32
	inputs  *engine.InputManager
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
	return &state{
		camera: rl.Camera3D{
			Position: rl.NewVector3(0, 35, 35),
			Target:   rl.NewVector3(0, 0, 0),
			Up:       rl.NewVector3(0, 1, 0),
			Fovy:     45,
		},
		inputs: engine.NewInputManager(),
	}
}

func run(st *state) error {
	tick := float32(1.0 / simulationHertz)
	accumulator := float32(0)

	for !rl.WindowShouldClose() {
		frameTime := float32(math.Min(maxFrameStep, float64(rl.GetFrameTime())))
		accumulator += frameTime

		st.inputs.Update(frameTime, st.camera)
		handleInput(st, st.inputs.State())

		for accumulator >= tick {
			update(st, tick)
			accumulator -= tick
		}

		alpha := accumulator / tick
		render(st, alpha)
	}

	return nil
}

func handleInput(st *state, input engine.InputState) {
	move := cameraMoveSpeed * input.FrameTime
	forward := rl.Vector3Subtract(st.camera.Target, st.camera.Position)
	forward.Y = 0
	if rl.Vector3Length(forward) < 0.0001 {
		forward = rl.NewVector3(0, 0, -1)
	}
	forward = rl.Vector3Normalize(forward)
	right := rl.Vector3CrossProduct(forward, rl.NewVector3(0, 1, 0))
	right = rl.Vector3Normalize(right)

	if input.CameraPan.Y != 0 {
		delta := rl.Vector3Scale(forward, move*input.CameraPan.Y)
		st.camera.Position = rl.Vector3Add(st.camera.Position, delta)
		st.camera.Target = rl.Vector3Add(st.camera.Target, delta)
	}
	if input.CameraPan.X != 0 {
		delta := rl.Vector3Scale(right, move*input.CameraPan.X)
		st.camera.Position = rl.Vector3Add(st.camera.Position, delta)
		st.camera.Target = rl.Vector3Add(st.camera.Target, delta)
	}

	if input.CameraYaw != 0 {
		angle := input.CameraYaw * cameraYawSpeed * input.FrameTime
		rotateAroundTarget(&st.camera, angle)
	}

	if input.CameraOrbit.X != 0 {
		angle := input.CameraOrbit.X * cameraOrbitSensitivity
		rotateAroundTarget(&st.camera, angle)
	}

	forward = rl.Vector3Subtract(st.camera.Target, st.camera.Position)
	forward.Y = 0
	if rl.Vector3Length(forward) < 0.0001 {
		forward = rl.NewVector3(0, 0, -1)
	}
	forward = rl.Vector3Normalize(forward)

	if input.CameraZoom != 0 {
		delta := rl.Vector3Scale(forward, input.CameraZoom*cameraZoomSpeed*input.FrameTime)
		st.camera.Position = rl.Vector3Add(st.camera.Position, delta)
	}

	height := rl.Vector3Length(rl.NewVector3(st.camera.Position.X, 0, st.camera.Position.Z))
	if st.camera.Position.Y < cameraMinHeight {
		st.camera.Position.Y = cameraMinHeight
	}
	if st.camera.Position.Y > cameraMaxHeight {
		st.camera.Position.Y = cameraMaxHeight
	}
	if height > cameraMaxHeight {
		scale := cameraMaxHeight / height
		st.camera.Position.X *= scale
		st.camera.Position.Z *= scale
	}

	rl.UpdateCameraPro(&st.camera, rl.NewVector3(0, 0, 0), rl.NewVector3(0, 0, 0), 0)
}

func rotateAroundTarget(camera *rl.Camera3D, angle float32) {
	pos := rl.Vector3Subtract(camera.Position, camera.Target)
	sin, cos := float32(math.Sin(float64(angle))), float32(math.Cos(float64(angle)))
	rotX := pos.X*cos - pos.Z*sin
	rotZ := pos.X*sin + pos.Z*cos
	camera.Position = rl.Vector3Add(camera.Target, rl.NewVector3(rotX, pos.Y, rotZ))
}

func update(st *state, dt float32) {
	st.elapsed += dt
}

func render(st *state, alpha float32) {
	_ = alpha // reserved for interpolation once entities exist.

	rl.BeginDrawing()
	rl.ClearBackground(rl.NewColor(20, 22, 34, 255))

	rl.BeginMode3D(st.camera)
	rl.DrawGrid(40, 1.0)
	rl.EndMode3D()

	rl.DrawText("Poly Commander Development Loop", 20, 20, 20, rl.RayWhite)
	rl.DrawText("WASD/Arrow: Pan | Mouse Wheel: Zoom | Q/E or MMB: Rotate", 20, 48, 16, rl.Gray)
	rl.DrawFPS(windowWidth-120, 20)
	rl.EndDrawing()
}
