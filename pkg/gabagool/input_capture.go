package gabagool

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

// InputMapping is the public alias for the input mapping type returned by the logger wizard.
type InputMapping = internal.InputMapping

// InputCaptureButton defines a virtual button to configure and its display name shown to the user.
type InputCaptureButton struct {
	Button      constants.VirtualButton // The virtual button to map
	DisplayName string                  // Label shown on screen (e.g. "A Button", "Jump")
}

// InputCaptureOptions configures the input mapping wizard component.
type InputCaptureOptions struct {
	// Title shown at the top of the wizard screen. Defaults to "Input Configuration".
	Title string
	// InstructionText is shown on an intro screen before mapping begins.
	// The user presses any button to continue. If empty, a default message is used.
	// Set to " " (space) to skip the instruction screen entirely.
	InstructionText string
	// ReleasedEarlyText is shown when the user releases a button before the hold completes.
	// Defaults to "Released too early".
	ReleasedEarlyText string
	RegisteredText    string
	// CompleteText is shown when all buttons have been mapped.
	// Defaults to "Configuration Complete!".
	CompleteText string
	// HoldDuration is how long a button must be held to register. Defaults to 1 second.
	HoldDuration time.Duration
	// Buttons to configure. Defaults to all standard buttons when empty.
	Buttons []InputCaptureButton
}

// defaultInputCaptureButtons returns the standard set of buttons to configure.
func defaultInputCaptureButtons() []InputCaptureButton {
	return []InputCaptureButton{
		{constants.VirtualButtonA, "A Button"},
		{constants.VirtualButtonB, "B Button"},
		{constants.VirtualButtonX, "X Button"},
		{constants.VirtualButtonY, "Y Button"},
		{constants.VirtualButtonUp, "D-Pad Up"},
		{constants.VirtualButtonDown, "D-Pad Down"},
		{constants.VirtualButtonLeft, "D-Pad Left"},
		{constants.VirtualButtonRight, "D-Pad Right"},
		{constants.VirtualButtonStart, "Start"},
		{constants.VirtualButtonSelect, "Select"},
		{constants.VirtualButtonL1, "L1"},
		{constants.VirtualButtonL2, "L2"},
		{constants.VirtualButtonR1, "R1"},
		{constants.VirtualButtonR2, "R2"},
		{constants.VirtualButtonMenu, "Menu"},
	}
}

// mappedInput stores the raw input code and its source type (keyboard, joystick, etc.).
type mappedInput struct {
	code   int
	source internal.Source
}

// ShowInputCapture runs an interactive wizard that prompts the user to press and hold
// each button on their controller, building a custom input mapping. Each button must
// be held for 1 second to confirm. Returns the completed mapping.
//
// An optional instruction screen is shown first (customizable via InstructionText).
// Use InputCaptureOptions to customize the title and the subset of buttons to configure.
// An empty Options value uses sensible defaults (all standard buttons).
func ShowInputCapture(options InputCaptureOptions) *InputMapping {
	s := newInputCaptureScreen(options)
	return s.finish(Run(s))
}

// buildMapping converts the collected button mappings into an InputMapping struct
// that can be used by the input processor or saved to JSON.
func buildMapping(mapped map[constants.VirtualButton]mappedInput) *internal.InputMapping {
	mapping := &internal.InputMapping{
		KeyboardMap:         make(map[sdl.Keycode]constants.VirtualButton),
		ControllerButtonMap: make(map[sdl.GameControllerButton]constants.VirtualButton),
		ControllerHatMap:    make(map[uint8]constants.VirtualButton),
		JoystickAxisMap:     make(map[uint8]internal.JoystickAxisMapping),
		JoystickButtonMap:   make(map[uint8]constants.VirtualButton),
		JoystickHatMap:      make(map[uint8]constants.VirtualButton),
	}

	for button, input := range mapped {
		switch input.source {
		case internal.SourceKeyboard:
			mapping.KeyboardMap[sdl.Keycode(input.code)] = button
		case internal.SourceController:
			mapping.ControllerButtonMap[sdl.GameControllerButton(input.code)] = button
		case internal.SourceJoystick:
			mapping.JoystickButtonMap[uint8(input.code)] = button
		case internal.SourceJoystickAxisPositive:
			axisMapping := mapping.JoystickAxisMap[uint8(input.code)]
			axisMapping.PositiveButton = button
			axisMapping.Threshold = 16000
			mapping.JoystickAxisMap[uint8(input.code)] = axisMapping
		case internal.SourceJoystickAxisNegative:
			axisMapping := mapping.JoystickAxisMap[uint8(input.code)]
			axisMapping.NegativeButton = button
			axisMapping.Threshold = 16000
			mapping.JoystickAxisMap[uint8(input.code)] = axisMapping
		case internal.SourceHatSwitch:
			mapping.JoystickHatMap[uint8(input.code)] = button
		}
	}

	internal.GetInternalLogger().Info("Input mapping complete",
		"totalMapped", len(mapped),
		"keyboardMappings", len(mapping.KeyboardMap),
		"controllerButtonMappings", len(mapping.ControllerButtonMap),
		"joystickButtonMappings", len(mapping.JoystickButtonMap),
		"joystickAxisMappings", len(mapping.JoystickAxisMap),
		"hatSwitchMappings", len(mapping.JoystickHatMap))

	return mapping
}
