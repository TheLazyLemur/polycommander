package engine

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// ButtonState captures button transitions for a single frame.
type ButtonState struct {
	Down     bool
	Pressed  bool
	Released bool
}

// Modifiers captures high-level modifier keys for the frame.
type Modifiers struct {
	Shift   bool
	Control bool
	Alt     bool
}

// InputState aggregates all sampled input for a single frame.
type InputState struct {
	FrameTime     float32
	Primary       ButtonState
	Secondary     ButtonState
	Alternate     ButtonState
	Modifiers     Modifiers
	MousePosition rl.Vector2
	MouseDelta    rl.Vector2
	MouseRay      rl.Ray

	CameraPan   rl.Vector2
	CameraOrbit rl.Vector2
	CameraZoom  float32
	CameraYaw   float32

	Dragging      bool
	DragCompleted bool
	DragStart     rl.Vector2
	DragCurrent   rl.Vector2

	AdditiveSelect bool
	QueueCommand   bool
}

// InputManager is responsible for updating the high-level input state each frame.
type InputManager struct {
	current       InputState
	previous      InputState
	dragOrigin    rl.Vector2
	dragActive    bool
	dragThreshold float32
}

// NewInputManager constructs an input manager with sensible defaults.
func NewInputManager() *InputManager {
	return &InputManager{dragThreshold: 4.0}
}

// Update samples window/input state and updates the current InputState for the frame.
func (m *InputManager) Update(dt float32, camera rl.Camera3D) {
	m.previous = m.current
	state := InputState{FrameTime: dt}

	// Modifiers
	state.Modifiers.Shift = rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	state.Modifiers.Control = rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	state.Modifiers.Alt = rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)

	// Buttons
	primaryDown := rl.IsMouseButtonDown(rl.MouseButtonLeft)
	secondaryDown := rl.IsMouseButtonDown(rl.MouseButtonRight)
	alternateDown := rl.IsMouseButtonDown(rl.MouseButtonMiddle)

	state.Primary = makeButtonState(primaryDown, m.previous.Primary)
	state.Secondary = makeButtonState(secondaryDown, m.previous.Secondary)
	state.Alternate = makeButtonState(alternateDown, m.previous.Alternate)

	// Mouse values
	state.MousePosition = rl.GetMousePosition()
	state.MouseDelta = rl.GetMouseDelta()
	state.MouseRay = rl.GetMouseRay(state.MousePosition, camera)

	// Camera translation
	var pan rl.Vector2
	if rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyUp) {
		pan.Y += 1
	}
	if rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyDown) {
		pan.Y -= 1
	}
	if rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyRight) {
		pan.X += 1
	}
	if rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyLeft) {
		pan.X -= 1
	}
	if rl.Vector2Length(pan) > 1 {
		pan = rl.Vector2Normalize(pan)
	}
	state.CameraPan = pan

	// Camera orbit via mouse drag (middle button) or alt + primary.
	if state.Alternate.Down || (state.Modifiers.Alt && state.Primary.Down) {
		state.CameraOrbit = state.MouseDelta
	}

	// Keyboard yaw helpers (Q/E).
	if rl.IsKeyDown(rl.KeyQ) {
		state.CameraYaw -= 1
	}
	if rl.IsKeyDown(rl.KeyE) {
		state.CameraYaw += 1
	}

	// Zoom from scroll wheel.
	state.CameraZoom = rl.GetMouseWheelMove()

	// Drag tracking for marquee selection.
	m.updateDrag(&state)

	state.AdditiveSelect = state.Modifiers.Shift
	state.QueueCommand = state.Modifiers.Shift

	m.current = state
}

func (m *InputManager) updateDrag(state *InputState) {
	if state.Primary.Pressed {
		m.dragOrigin = state.MousePosition
		m.dragActive = false
	}

	if state.Primary.Down {
		distance := rl.Vector2Distance(state.MousePosition, m.dragOrigin)
		if !m.dragActive && distance >= m.dragThreshold {
			m.dragActive = true
		}
		if m.dragActive {
			state.Dragging = true
			state.DragStart = m.dragOrigin
			state.DragCurrent = state.MousePosition
		}
	} else {
		if m.dragActive && state.Primary.Released {
			state.DragCompleted = true
			state.DragStart = m.dragOrigin
			state.DragCurrent = state.MousePosition
		}
		m.dragActive = false
	}
}

// State returns the latest input state snapshot.
func (m *InputManager) State() InputState {
	return m.current
}

func makeButtonState(down bool, previous ButtonState) ButtonState {
	return ButtonState{
		Down:     down,
		Pressed:  down && !previous.Down,
		Released: !down && previous.Down,
	}
}
