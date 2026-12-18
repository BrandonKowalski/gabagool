package internal

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

var globalInputProcessor *Processor
var gameControllers []*sdl.GameController
var rawJoysticks []*sdl.Joystick

func InitInputProcessor() {
	globalInputProcessor = NewInputProcessor()

	numJoysticks := sdl.NumJoysticks()
	GetInternalLogger().Debug("Detecting controllers", "joystick_count", numJoysticks)

	for i := 0; i < numJoysticks; i++ {
		if sdl.IsGameController(i) && !opensAsRawJoystick(sdl.JoystickNameForIndex(i)) {
			controller := sdl.GameControllerOpen(i)
			if controller != nil {
				name := controller.Name()

				// Register this joystick INDEX (not instance ID) as being handled by a game controller
				globalInputProcessor.RegisterGameControllerJoystickIndex(i)

				GetInternalLogger().Debug("Opened game controller",
					"index", i,
					"name", name,
				)

				gameControllers = append(gameControllers, controller)
			} else {
				GetInternalLogger().Error("Failed to open game controller", "index", i)
			}
		} else {
			joystick := sdl.JoystickOpen(i)
			if joystick != nil {
				name := joystick.Name()
				GetInternalLogger().Debug("Opened raw joystick (not a standard game controller)",
					"index", i,
					"name", name,
				)

				rawJoysticks = append(rawJoysticks, joystick)
			} else {
				GetInternalLogger().Debug("Failed to open raw joystick", "index", i)
			}
		}
	}

	GetInternalLogger().Debug("Controller detection complete",
		"game_controllers", len(gameControllers),
		"raw_joysticks", len(rawJoysticks),
		"total_joysticks", numJoysticks,
	)
}

func GetInputProcessor() *Processor {
	return globalInputProcessor
}

// InstallInputEventFilter drops unmapped axis-motion events so they can't flood the SDL queue.
func InstallInputEventFilter() {
	sdl.SetEventFilterFunc(func(e sdl.Event, _ interface{}) bool {
		ip := globalInputProcessor
		if ip == nil || ip.mapping == nil {
			return true
		}
		switch ev := e.(type) {
		case *sdl.ControllerAxisEvent:
			_, mapped := ip.mapping.JoystickAxisMap[ev.Axis]
			return mapped
		case *sdl.JoyAxisEvent:
			_, mapped := ip.mapping.JoystickAxisMap[ev.Axis]
			return mapped
		}
		return true
	}, nil)
}

// ReloadMapping reloads the input mapping from the current configuration.
// This allows settings like face button swapping to take effect at runtime.
func (ip *Processor) ReloadMapping() {
	ip.mapping = GetInputMapping()
}

// SetDisabledInputSources replaces the processor's disabled-sources config.
// Changes take effect immediately for all subsequent events.
func (ip *Processor) SetDisabledInputSources(s DisabledInputSources) {
	ip.disabledSources = s
}

// SetDisabledInputSources updates the disabled input sources on the global processor.
func SetDisabledInputSources(s DisabledInputSources) {
	if globalInputProcessor != nil {
		globalInputProcessor.SetDisabledInputSources(s)
	}
}

func isEnvDisabled(envVar string) bool {
	v := os.Getenv(envVar)
	return v == "1" || v == "true"
}

// isKeyboardDisabled returns true when keyboard events should be suppressed.
func (ip *Processor) isKeyboardDisabled() bool {
	return ip.disabledSources.Keyboard || isEnvDisabled(constants.DisableKeyboardInputEnvVar) || isMy355Platform()
}

func KeyboardInputDisabled() bool {
	if ip := GetInputProcessor(); ip != nil {
		return ip.isKeyboardDisabled()
	}
	return isEnvDisabled(constants.DisableKeyboardInputEnvVar) || isMy355Platform()
}

// isControllerDisabled returns true when controller events should be suppressed,
// either via the programmatic setting or the DISABLE_CONTROLLER_INPUT env var.
func (ip *Processor) isControllerDisabled() bool {
	return ip.disabledSources.Controller || isEnvDisabled(constants.DisableControllerInputEnvVar)
}

// isJoystickDisabled returns true when joystick events should be suppressed,
// either via the programmatic setting or the DISABLE_JOYSTICK_INPUT env var.
func (ip *Processor) isJoystickDisabled() bool {
	return ip.disabledSources.Joystick || isEnvDisabled(constants.DisableJoystickInputEnvVar)
}

// DisabledInputSources controls which physical input event types are ignored by
// the processor. The zero value enables all sources (safe default).
// Use SetDisabledInputSources to change this at any time.
type DisabledInputSources struct {
	Keyboard   bool // ignore sdl.KeyboardEvent
	Controller bool // ignore sdl.ControllerButtonEvent and sdl.ControllerAxisEvent
	Joystick   bool // ignore sdl.JoyButtonEvent, sdl.JoyAxisEvent, and sdl.JoyHatEvent
}

// Processor handles input mapping from physical devices to virtual buttons.
// It processes SDL events and converts them to a unified input format,
// supporting keyboard, game controllers, joysticks, and hat switches.
// Also handles combo detection (chords and sequences).
type Processor struct {
	mapping                       *InputMapping
	disabledSources               DisabledInputSources
	gameControllerJoystickIndices map[int]bool
	axisStates                    map[uint8]int8  // tracks which direction each axis is pressed: -1 (negative), 0 (none), 1 (positive)
	hatStates                     map[uint8]uint8 // tracks the current hat position
	eventQueue                    []*Event        // queue for events that need to be processed

	// Combo detection state
	buttonStates     map[constants.VirtualButton]buttonState // tracks press times for each button
	comboMu          sync.Mutex
	registeredCombos []*registeredCombo // all registered combos
	comboEventQueue  []*ComboEvent      // queue for combo events
	sequenceBuffer   []sequenceEntry    // recent button presses for sequence detection
}

// buttonState tracks when a button was pressed
type buttonState struct {
	Pressed   bool
	PressTime time.Time
}

// registeredCombo holds combo configuration
type registeredCombo struct {
	ID       string
	Type     ComboType
	Buttons  []constants.VirtualButton
	Chord    *ChordOptions
	Sequence *SequenceOptions
	active   bool // For chords: currently held. For sequences: just triggered (reset on next press).
	blocked  bool
	pending  *time.Timer
}

// sequenceEntry records a button press for sequence matching
type sequenceEntry struct {
	Button constants.VirtualButton
	Time   time.Time
}

func NewInputProcessor() *Processor {
	return &Processor{
		mapping:                       GetInputMapping(),
		gameControllerJoystickIndices: make(map[int]bool),
		axisStates:                    make(map[uint8]int8),
		hatStates:                     make(map[uint8]uint8),
		buttonStates:                  make(map[constants.VirtualButton]buttonState),
		registeredCombos:              make([]*registeredCombo, 0),
	}
}

func (ip *Processor) RegisterGameControllerJoystickIndex(joystickIndex int) {
	ip.gameControllerJoystickIndices[joystickIndex] = true
}

func (ip *Processor) IsGameControllerJoystick(joystickIndex int) bool {
	return ip.gameControllerJoystickIndices[joystickIndex]
}

// RegisterChord registers a chord combination (multiple buttons pressed simultaneously)
func (ip *Processor) RegisterChord(id string, buttons []constants.VirtualButton, opts ChordOptions) error {
	if len(buttons) < 2 {
		return fmt.Errorf("chord requires at least 2 buttons")
	}
	if opts.Window == 0 {
		opts.Window = 100 * time.Millisecond
	}

	ip.comboMu.Lock()
	defer ip.comboMu.Unlock()
	ip.registeredCombos = append(ip.registeredCombos, &registeredCombo{
		ID:      id,
		Type:    ComboTypeChord,
		Buttons: buttons,
		Chord:   &opts,
	})
	return nil
}

// RegisterSequence registers a sequence combination (buttons pressed in order)
func (ip *Processor) RegisterSequence(id string, buttons []constants.VirtualButton, opts SequenceOptions) error {
	if len(buttons) < 2 {
		return fmt.Errorf("sequence requires at least 2 buttons")
	}
	if opts.Timeout == 0 {
		opts.Timeout = 500 * time.Millisecond
	}

	ip.comboMu.Lock()
	defer ip.comboMu.Unlock()
	ip.registeredCombos = append(ip.registeredCombos, &registeredCombo{
		ID:       id,
		Type:     ComboTypeSequence,
		Buttons:  buttons,
		Sequence: &opts,
	})
	return nil
}

// UnregisterCombo removes a combo by ID
func (ip *Processor) UnregisterCombo(id string) {
	ip.comboMu.Lock()
	defer ip.comboMu.Unlock()
	for i, combo := range ip.registeredCombos {
		if combo.ID == id {
			combo.stopPending()
			ip.registeredCombos = append(ip.registeredCombos[:i], ip.registeredCombos[i+1:]...)
			return
		}
	}
}

// ClearCombos removes all registered combos
func (ip *Processor) ClearCombos() {
	ip.comboMu.Lock()
	defer ip.comboMu.Unlock()
	for _, combo := range ip.registeredCombos {
		combo.stopPending()
	}
	ip.registeredCombos = nil
	ip.sequenceBuffer = nil
}

// createEvent creates an Event and updates button state for combo detection
func (ip *Processor) createEvent(button constants.VirtualButton, pressed bool, source Source, rawCode int) *Event {
	ip.updateButtonState(button, pressed)
	return &Event{
		Button:  button,
		Pressed: pressed,
		Source:  source,
		RawCode: rawCode,
	}
}

func (ip *Processor) ProcessSDLEvent(event sdl.Event) *Event {
	// If there are queued events, return those first
	if len(ip.eventQueue) > 0 {
		evt := ip.eventQueue[0]
		ip.eventQueue = ip.eventQueue[1:]
		return evt
	}

	return ip.processOne(event)
}

func (ip *Processor) ProcessSDLEventAll(event sdl.Event) []*Event {
	var out []*Event
	if evt := ip.processOne(event); evt != nil {
		out = append(out, evt)
	}
	out = append(out, ip.eventQueue...)
	ip.eventQueue = nil
	return out
}

func (ip *Processor) processOne(event sdl.Event) *Event {
	logger := GetInternalLogger()

	switch e := event.(type) {
	case *sdl.KeyboardEvent:
		if ip.isKeyboardDisabled() {
			return nil
		}
		keyCode := e.Keysym.Sym
		keyName := sdl.GetKeyName(keyCode)
		if button, exists := ip.mapping.KeyboardMap[keyCode]; exists {
			if e.Type == sdl.KEYDOWN {
				logger.Debug("Keyboard input mapped",
					"physical", keyName,
					"keyCode", fmt.Sprintf("%s (%d)", keyName, keyCode),
					"virtualButton", button.GetName())
			}
			return ip.createEvent(button, e.Type == sdl.KEYDOWN, SourceKeyboard, int(keyCode))
		}
		logger.Debug("Keyboard input not mapped",
			"key_code", fmt.Sprintf("%s (%d)", keyName, keyCode),
			"mappingSize", len(ip.mapping.KeyboardMap))
	case *sdl.ControllerButtonEvent:
		if ip.isControllerDisabled() {
			return nil
		}
		buttonName := sdl.GameControllerGetStringForButton(sdl.GameControllerButton(e.Button))
		if button, exists := ip.mapping.ControllerButtonMap[sdl.GameControllerButton(e.Button)]; exists {
			if e.Type == sdl.CONTROLLERBUTTONDOWN {
				logger.Debug("Controller button mapped",
					"physical", buttonName,
					"buttonCode", fmt.Sprintf("%s (%d)", buttonName, e.Button),
					"virtualButton", button.GetName())
			}
			return ip.createEvent(button, e.Type == sdl.CONTROLLERBUTTONDOWN, SourceController, int(e.Button))
		}
		logger.Debug("Controller button not mapped",
			"button_code", fmt.Sprintf("%s (%d)", buttonName, e.Button))
	case *sdl.JoyHatEvent:
		if ip.isJoystickDisabled() {
			return nil
		}
		previousValue := ip.hatStates[e.Hat]
		ip.hatStates[e.Hat] = e.Value

		// If previous direction was set and different from new value, generate release event
		if previousValue != sdl.HAT_CENTERED && previousValue != e.Value {
			if button, exists := ip.mapping.JoystickHatMap[previousValue]; exists {
				hatDirection := getHatDirectionName(previousValue)
				logger.Debug("Joy hat released (direction change)",
					"hat_value", fmt.Sprintf("%s (%d)", hatDirection, previousValue),
					"virtual_button", button.GetName())

				// If new direction is also mapped, queue the press event
				if e.Value != sdl.HAT_CENTERED {
					if newButton, exists := ip.mapping.JoystickHatMap[e.Value]; exists {
						newHatDirection := getHatDirectionName(e.Value)
						logger.Debug("Joy hat pressed (queued)",
							"hat_value", fmt.Sprintf("%s (%d)", newHatDirection, e.Value),
							"virtual_button", newButton.GetName())
						// Queue the press event with combo tracking
						ip.updateButtonState(newButton, true)
						ip.eventQueue = append(ip.eventQueue, &Event{
							Button:  newButton,
							Pressed: true,
							Source:  SourceHatSwitch,
							RawCode: int(e.Value),
						})
					}
				}

				return ip.createEvent(button, false, SourceHatSwitch, int(previousValue))
			}
		}

		// If hat moved to a new direction (and previous was centered), generate press event
		if e.Value != sdl.HAT_CENTERED {
			hatDirection := getHatDirectionName(e.Value)
			if button, exists := ip.mapping.JoystickHatMap[e.Value]; exists {
				logger.Debug("Joy hat mapped",
					"hat_value", fmt.Sprintf("%s (%d)", hatDirection, e.Value),
					"virtual_button", button.GetName())
				return ip.createEvent(button, true, SourceHatSwitch, int(e.Value))
			}
			logger.Debug("Joy hat not mapped",
				"hat_value", fmt.Sprintf("%s (%d)", hatDirection, e.Value))
		}

		// If hat returned to center from a direction
		if e.Value == sdl.HAT_CENTERED && previousValue != sdl.HAT_CENTERED {
			if button, exists := ip.mapping.JoystickHatMap[previousValue]; exists {
				hatDirection := getHatDirectionName(previousValue)
				logger.Debug("Joy hat released (centered)",
					"hat_value", fmt.Sprintf("%s (%d)", hatDirection, previousValue),
					"virtual_button", button.GetName())
				return ip.createEvent(button, false, SourceHatSwitch, int(previousValue))
			}
		}
	case *sdl.ControllerAxisEvent:
		if ip.isControllerDisabled() {
			return nil
		}
		axisName := sdl.GameControllerGetStringForAxis(sdl.GameControllerAxis(e.Axis))
		if axisConfig, exists := ip.mapping.JoystickAxisMap[e.Axis]; exists {
			previousState := ip.axisStates[e.Axis]
			var newState int8 = 0

			// Determine new state
			if e.Value > axisConfig.Threshold {
				newState = 1
			} else if e.Value < -axisConfig.Threshold && axisConfig.NegativeButton != constants.VirtualButtonUnassigned {
				newState = -1
			}

			// If state changed, generate appropriate event
			if newState != previousState {
				ip.axisStates[e.Axis] = newState

				// Generate release event for previous state
				if previousState == 1 {
					logger.Debug("Controller axis positive released",
						"axis_code", fmt.Sprintf("%s+ (%d)", axisName, e.Axis),
						"value", e.Value,
						"virtual_button", axisConfig.PositiveButton.GetName())
					return ip.createEvent(axisConfig.PositiveButton, false, SourceController, int(e.Axis))
				} else if previousState == -1 {
					logger.Debug("Controller axis negative released",
						"axis_code", fmt.Sprintf("%s- (%d)", axisName, e.Axis),
						"value", e.Value,
						"virtual_button", axisConfig.NegativeButton.GetName())
					return ip.createEvent(axisConfig.NegativeButton, false, SourceController, int(e.Axis))
				}

				// Generate press event for new state
				if newState == 1 {
					logger.Debug("Controller axis positive threshold exceeded",
						"axis_code", fmt.Sprintf("%s+ (%d)", axisName, e.Axis),
						"value", e.Value,
						"threshold", axisConfig.Threshold,
						"virtual_button", axisConfig.PositiveButton.GetName())
					return ip.createEvent(axisConfig.PositiveButton, true, SourceController, int(e.Axis))
				} else if newState == -1 {
					logger.Debug("Controller axis negative threshold exceeded",
						"axis_code", fmt.Sprintf("%s- (%d)", axisName, e.Axis),
						"value", e.Value,
						"threshold", axisConfig.Threshold,
						"virtual_button", axisConfig.NegativeButton.GetName())
					return ip.createEvent(axisConfig.NegativeButton, true, SourceController, int(e.Axis))
				}
			}
		}
		logger.Debug("Controller axis not mapped or threshold not exceeded",
			"axis_code", fmt.Sprintf("%s (%d)", axisName, e.Axis),
			"value", e.Value)
	case *sdl.JoyButtonEvent:
		if ip.isJoystickDisabled() {
			return nil
		}
		joyButtonName := getJoyButtonName(e.Button)
		if button, exists := ip.mapping.JoystickButtonMap[e.Button]; exists {
			logger.Debug("Joy button mapped",
				"button_code", fmt.Sprintf("%s (%d)", joyButtonName, e.Button),
				"virtual_button", button.GetName())
			return ip.createEvent(button, e.Type == sdl.JOYBUTTONDOWN, SourceJoystick, int(e.Button))
		}
		logger.Debug("Joy button not mapped",
			"button_code", fmt.Sprintf("%s (%d)", joyButtonName, e.Button))
	case *sdl.JoyAxisEvent:
		if ip.isJoystickDisabled() {
			return nil
		}
		joyAxisName := getJoyAxisName(e.Axis)
		if axisConfig, exists := ip.mapping.JoystickAxisMap[e.Axis]; exists {
			previousState := ip.axisStates[e.Axis]
			var newState int8 = 0

			// Determine new state
			if e.Value > axisConfig.Threshold {
				newState = 1
			} else if e.Value < -axisConfig.Threshold && axisConfig.NegativeButton != constants.VirtualButtonUnassigned {
				newState = -1
			}

			// If state changed, generate appropriate event
			if newState != previousState {
				ip.axisStates[e.Axis] = newState

				// Generate release event for previous state
				if previousState == 1 {
					logger.Debug("Joy axis positive released",
						"axis_code", fmt.Sprintf("%s+ (%d)", joyAxisName, e.Axis),
						"value", e.Value,
						"virtual_button", axisConfig.PositiveButton.GetName())
					return ip.createEvent(axisConfig.PositiveButton, false, SourceJoystick, int(e.Axis))
				} else if previousState == -1 {
					logger.Debug("Joy axis negative released",
						"axis_code", fmt.Sprintf("%s- (%d)", joyAxisName, e.Axis),
						"value", e.Value,
						"virtual_button", axisConfig.NegativeButton.GetName())
					return ip.createEvent(axisConfig.NegativeButton, false, SourceJoystick, int(e.Axis))
				}

				// Generate press event for new state
				if newState == 1 {
					logger.Debug("Joy axis positive threshold exceeded",
						"axis_code", fmt.Sprintf("%s+ (%d)", joyAxisName, e.Axis),
						"value", e.Value,
						"threshold", axisConfig.Threshold,
						"virtual_button", axisConfig.PositiveButton.GetName())
					return ip.createEvent(axisConfig.PositiveButton, true, SourceJoystick, int(e.Axis))
				} else if newState == -1 {
					logger.Debug("Joy axis negative threshold exceeded",
						"axis_code", fmt.Sprintf("%s- (%d)", joyAxisName, e.Axis),
						"value", e.Value,
						"threshold", axisConfig.Threshold,
						"virtual_button", axisConfig.NegativeButton.GetName())
					return ip.createEvent(axisConfig.NegativeButton, true, SourceJoystick, int(e.Axis))
				}
			}
		}
		logger.Debug("Joy axis not mapped or threshold not exceeded",
			"axis_code", fmt.Sprintf("%s (%d)", joyAxisName, e.Axis),
			"value", e.Value)
	}
	return nil
}

func getHatDirectionName(value uint8) string {
	switch value {
	case sdl.HAT_UP:
		return "Hat Up"
	case sdl.HAT_DOWN:
		return "Hat Down"
	case sdl.HAT_LEFT:
		return "Hat Left"
	case sdl.HAT_RIGHT:
		return "Hat Right"
	case sdl.HAT_LEFTUP:
		return "Hat Left Up"
	case sdl.HAT_LEFTDOWN:
		return "Hat Left Down"
	case sdl.HAT_RIGHTUP:
		return "Hat Right Up"
	case sdl.HAT_RIGHTDOWN:
		return "Hat Right Down"
	default:
		return "Hat Unknown"
	}
}

func getJoyButtonName(button uint8) string {
	return fmt.Sprintf("JoyButton%d", button)
}

func getJoyAxisName(axis uint8) string {
	return fmt.Sprintf("JoyAxis%d", axis)
}

func CloseAllControllers() {
	for _, controller := range gameControllers {
		if controller != nil {
			controller.Close()
		}
	}
	for _, joystick := range rawJoysticks {
		if joystick != nil {
			joystick.Close()
		}
	}
}

// ProcessComboEvent returns the next queued combo event, if any
func (ip *Processor) ProcessComboEvent() *ComboEvent {
	ip.comboMu.Lock()
	defer ip.comboMu.Unlock()
	if len(ip.comboEventQueue) > 0 {
		evt := ip.comboEventQueue[0]
		ip.comboEventQueue = ip.comboEventQueue[1:]
		return evt
	}
	return nil
}

// updateButtonState updates tracking for a button and triggers combo checks
func (ip *Processor) updateButtonState(button constants.VirtualButton, pressed bool) {
	now := time.Now()

	ip.comboMu.Lock()
	var callbacks []ComboCallback
	defer func() {
		ip.comboMu.Unlock()
		for _, cb := range callbacks {
			cb()
		}
	}()

	ip.buttonStates[button] = buttonState{
		Pressed:   pressed,
		PressTime: now,
	}

	if pressed {
		ip.addToSequenceBuffer(button, now)
		ip.blockStrictChords(button)
		callbacks = append(callbacks, ip.checkChords(now)...)
		callbacks = append(callbacks, ip.checkSequences(now)...)
	} else {
		callbacks = append(callbacks, ip.checkChordReleases()...)
	}
}

func (c *registeredCombo) has(button constants.VirtualButton) bool {
	for _, b := range c.Buttons {
		if b == button {
			return true
		}
	}
	return false
}

func (c *registeredCombo) stopPending() {
	if c.pending != nil {
		c.pending.Stop()
		c.pending = nil
	}
}

func (ip *Processor) anyPressed(buttons []constants.VirtualButton) bool {
	for _, b := range buttons {
		if ip.buttonStates[b].Pressed {
			return true
		}
	}
	return false
}

func (ip *Processor) otherPressed(c *registeredCombo) bool {
	for b, state := range ip.buttonStates {
		if state.Pressed && !c.has(b) {
			return true
		}
	}
	return false
}

func (ip *Processor) blockStrictChords(button constants.VirtualButton) {
	for _, combo := range ip.registeredCombos {
		if combo.Type != ComboTypeChord || !combo.Chord.Strict || combo.has(button) {
			continue
		}
		combo.stopPending()
		if ip.anyPressed(combo.Buttons) {
			combo.blocked = true
		}
	}
}

func (ip *Processor) triggerChord(combo *registeredCombo) []ComboCallback {
	combo.active = true
	ip.comboEventQueue = append(ip.comboEventQueue, &ComboEvent{
		ComboID:   combo.ID,
		ComboType: ComboTypeChord,
		Buttons:   combo.Buttons,
		Triggered: true,
	})
	if combo.Chord.OnTrigger != nil {
		return []ComboCallback{combo.Chord.OnTrigger}
	}
	return nil
}

func (ip *Processor) startHold(combo *registeredCombo) {
	var timer *time.Timer
	timer = time.AfterFunc(combo.Chord.Hold, func() {
		ip.comboMu.Lock()
		if combo.pending != timer {
			ip.comboMu.Unlock()
			return
		}
		combo.pending = nil
		callbacks := ip.triggerChord(combo)
		ip.comboMu.Unlock()
		for _, cb := range callbacks {
			cb()
		}
	})
	combo.pending = timer
}

// addToSequenceBuffer adds a button press to the sequence buffer
func (ip *Processor) addToSequenceBuffer(button constants.VirtualButton, t time.Time) {
	ip.sequenceBuffer = append(ip.sequenceBuffer, sequenceEntry{
		Button: button,
		Time:   t,
	})

	// Limit buffer size to prevent unbounded growth
	maxBufferSize := 20
	if len(ip.sequenceBuffer) > maxBufferSize {
		ip.sequenceBuffer = ip.sequenceBuffer[len(ip.sequenceBuffer)-maxBufferSize:]
	}
}

// checkChords checks if any chord combinations are satisfied
func (ip *Processor) checkChords(now time.Time) []ComboCallback {
	var callbacks []ComboCallback
	for _, combo := range ip.registeredCombos {
		if combo.Type != ComboTypeChord || combo.active || combo.pending != nil || combo.blocked {
			continue
		}

		allPressed := true
		var earliestPress, latestPress time.Time

		for _, btn := range combo.Buttons {
			state, exists := ip.buttonStates[btn]
			if !exists || !state.Pressed {
				allPressed = false
				break
			}
			if earliestPress.IsZero() || state.PressTime.Before(earliestPress) {
				earliestPress = state.PressTime
			}
			if state.PressTime.After(latestPress) {
				latestPress = state.PressTime
			}
		}

		if !allPressed || latestPress.Sub(earliestPress) > combo.Chord.Window {
			continue
		}
		if combo.Chord.Strict && ip.otherPressed(combo) {
			combo.blocked = true
			continue
		}
		if combo.Chord.Hold > 0 {
			ip.startHold(combo)
			continue
		}
		callbacks = append(callbacks, ip.triggerChord(combo)...)
	}
	return callbacks
}

// checkChordReleases checks if any active chords are released
func (ip *Processor) checkChordReleases() []ComboCallback {
	var callbacks []ComboCallback
	for _, combo := range ip.registeredCombos {
		if combo.Type != ComboTypeChord {
			continue
		}
		if combo.blocked && !ip.anyPressed(combo.Buttons) {
			combo.blocked = false
		}
		allPressed := true
		for _, btn := range combo.Buttons {
			if !ip.buttonStates[btn].Pressed {
				allPressed = false
				break
			}
		}
		if allPressed {
			continue
		}
		combo.stopPending()
		if !combo.active {
			continue
		}
		combo.active = false
		ip.comboEventQueue = append(ip.comboEventQueue, &ComboEvent{
			ComboID:   combo.ID,
			ComboType: ComboTypeChord,
			Buttons:   combo.Buttons,
			Triggered: false,
		})
		if combo.Chord.OnRelease != nil {
			callbacks = append(callbacks, combo.Chord.OnRelease)
		}
	}
	return callbacks
}

// checkSequences checks if any sequence combinations are complete
func (ip *Processor) checkSequences(now time.Time) []ComboCallback {
	var callbacks []ComboCallback
	for _, combo := range ip.registeredCombos {
		if combo.Type != ComboTypeSequence {
			continue
		}

		if ip.matchesSequence(combo, now) {
			ip.comboEventQueue = append(ip.comboEventQueue, &ComboEvent{
				ComboID:   combo.ID,
				ComboType: ComboTypeSequence,
				Buttons:   combo.Buttons,
				Triggered: true,
			})
			if combo.Sequence.OnTrigger != nil {
				callbacks = append(callbacks, combo.Sequence.OnTrigger)
			}
			// Clear the matched portion from buffer to prevent re-triggering
			ip.sequenceBuffer = ip.sequenceBuffer[:0]
		}
	}
	return callbacks
}

// matchesSequence checks if the sequence buffer matches a sequence combo
func (ip *Processor) matchesSequence(combo *registeredCombo, now time.Time) bool {
	if len(ip.sequenceBuffer) < len(combo.Buttons) {
		return false
	}

	// Check from the end of the buffer
	bufferStart := len(ip.sequenceBuffer) - len(combo.Buttons)

	for i, btn := range combo.Buttons {
		entry := ip.sequenceBuffer[bufferStart+i]

		if entry.Button != btn {
			return false
		}

		// Check timeout between entries
		if i > 0 {
			prevEntry := ip.sequenceBuffer[bufferStart+i-1]
			if entry.Time.Sub(prevEntry.Time) > combo.Sequence.Timeout {
				return false
			}
		}
	}

	// If strict mode, ensure no other buttons were pressed during the sequence window
	if combo.Sequence.Strict && bufferStart > 0 {
		firstEntryTime := ip.sequenceBuffer[bufferStart].Time
		// Check if any earlier entries are within the timeout window of the sequence start
		for j := bufferStart - 1; j >= 0; j-- {
			if now.Sub(ip.sequenceBuffer[j].Time) < combo.Sequence.Timeout*time.Duration(len(combo.Buttons)) {
				return false
			}
		}
		_ = firstEntryTime // used for documentation purposes
	}

	return true
}
