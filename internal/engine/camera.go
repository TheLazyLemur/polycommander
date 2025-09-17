package engine

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// CameraController manages the RTS camera rig.
type CameraController struct {
	camera           rl.Camera3D
	minHeight        float32
	maxHeight        float32
	moveSpeed        float32
	zoomSpeed        float32
	yawSpeed         float32
	orbitSensitivity float32
}

// CameraConfig describes the initial camera configuration.
type CameraConfig struct {
	Position         rl.Vector3
	Target           rl.Vector3
	Up               rl.Vector3
	Fovy             float32
	MinHeight        float32
	MaxHeight        float32
	MoveSpeed        float32
	ZoomSpeed        float32
	YawSpeed         float32
	OrbitSensitivity float32
}

// NewCameraController constructs a controller from config and an initial camera.
func NewCameraController(cfg CameraConfig) *CameraController {
	cam := rl.Camera3D{
		Position:   cfg.Position,
		Target:     cfg.Target,
		Up:         cfg.Up,
		Fovy:       cfg.Fovy,
		Projection: rl.CameraPerspective,
	}

	return &CameraController{
		camera:           cam,
		minHeight:        cfg.MinHeight,
		maxHeight:        cfg.MaxHeight,
		moveSpeed:        cfg.MoveSpeed,
		zoomSpeed:        cfg.ZoomSpeed,
		yawSpeed:         cfg.YawSpeed,
		orbitSensitivity: cfg.OrbitSensitivity,
	}
}

// Camera returns the underlying raylib camera.
func (c *CameraController) Camera() rl.Camera3D {
	return c.camera
}

// Update applies input to the camera and returns the updated camera.
func (c *CameraController) Update(input InputState) rl.Camera3D {
	c.applyMovement(input)
	c.applyRotation(input)
	c.applyZoom(input)
	c.clampHeight()

	rl.UpdateCameraPro(&c.camera, rl.NewVector3(0, 0, 0), rl.NewVector3(0, 0, 0), 0)
	return c.camera
}

func (c *CameraController) applyMovement(input InputState) {
	if input.FrameTime <= 0 {
		return
	}

	forward := rl.Vector3Subtract(c.camera.Target, c.camera.Position)
	forward.Y = 0
	if rl.Vector3Length(forward) < 0.0001 {
		forward = rl.NewVector3(0, 0, -1)
	}
	forward = rl.Vector3Normalize(forward)
	right := rl.Vector3CrossProduct(forward, rl.NewVector3(0, 1, 0))
	right = rl.Vector3Normalize(right)

	move := c.moveSpeed * input.FrameTime

	if input.CameraPan.Y != 0 {
		delta := rl.Vector3Scale(forward, move*input.CameraPan.Y)
		c.camera.Position = rl.Vector3Add(c.camera.Position, delta)
		c.camera.Target = rl.Vector3Add(c.camera.Target, delta)
	}
	if input.CameraPan.X != 0 {
		delta := rl.Vector3Scale(right, move*input.CameraPan.X)
		c.camera.Position = rl.Vector3Add(c.camera.Position, delta)
		c.camera.Target = rl.Vector3Add(c.camera.Target, delta)
	}
}

func (c *CameraController) applyRotation(input InputState) {
	angle := input.CameraYaw * c.yawSpeed * input.FrameTime
	angle += input.CameraOrbit.X * c.orbitSensitivity
	if angle == 0 {
		return
	}

	pos := rl.Vector3Subtract(c.camera.Position, c.camera.Target)
	sin, cos := float32(math.Sin(float64(angle))), float32(math.Cos(float64(angle)))
	rotX := pos.X*cos - pos.Z*sin
	rotZ := pos.X*sin + pos.Z*cos
	c.camera.Position = rl.Vector3Add(c.camera.Target, rl.NewVector3(rotX, pos.Y, rotZ))
}

func (c *CameraController) applyZoom(input InputState) {
	if input.CameraZoom == 0 {
		return
	}

	forward := rl.Vector3Subtract(c.camera.Target, c.camera.Position)
	forward.Y = 0
	if rl.Vector3Length(forward) < 0.0001 {
		forward = rl.NewVector3(0, 0, -1)
	}
	forward = rl.Vector3Normalize(forward)

	delta := rl.Vector3Scale(forward, input.CameraZoom*c.zoomSpeed*input.FrameTime)
	c.camera.Position = rl.Vector3Add(c.camera.Position, delta)
}

func (c *CameraController) clampHeight() {
	if c.camera.Position.Y < c.minHeight {
		c.camera.Position.Y = c.minHeight
	}
	if c.camera.Position.Y > c.maxHeight {
		c.camera.Position.Y = c.maxHeight
	}

	height := rl.Vector3Length(rl.NewVector3(c.camera.Position.X, 0, c.camera.Position.Z))
	if height > c.maxHeight {
		scale := c.maxHeight / height
		c.camera.Position.X *= scale
		c.camera.Position.Z *= scale
	}
}
