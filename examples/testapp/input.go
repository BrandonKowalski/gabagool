package main

import (
	"errors"
	"fmt"
	"time"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
)

func chordScenario(name string, hold time.Duration, strict bool) scenario {
	return scenario{name, func() (string, error) {
		fired := make(chan time.Time, 1)
		buttons := []constants.VirtualButton{
			constants.VirtualButtonL1, constants.VirtualButtonR1,
			constants.VirtualButtonStart, constants.VirtualButtonSelect,
		}
		if err := gaba.RegisterChord("testapp-chord", buttons, gaba.ChordOptions{
			Window: 1500 * time.Millisecond,
			Hold:   hold,
			Strict: strict,
			OnTrigger: func() {
				select {
				case fired <- time.Now():
				default:
				}
			},
		}); err != nil {
			return "", err
		}
		defer gaba.UnregisterCombo("testapp-chord")
		msg := "Press L1, R1, Start and Select together and hold them for " + hold.String() + "."
		if strict {
			msg += "\nAny other button cancels the hold."
		}
		start := time.Now()
		return gaba.ProcessMessage(msg, gaba.ProcessMessageOptions{
			CancelButton:    constants.VirtualButtonB,
			FooterHelpItems: []gaba.FooterHelpItem{{ButtonName: "B", HelpText: "Give up"}},
		}, func() (string, error) {
			select {
			case t := <-fired:
				return "Chord fired after " + t.Sub(start).Round(100*time.Millisecond).String(), nil
			case <-time.After(2 * time.Minute):
				return "", errors.New("chord did not fire within 2 minutes")
			}
		})
	}}
}

func inputScenarios() []scenario {
	return []scenario{
		chordScenario("Chord hold 5s, strict", 5*time.Second, true),
		chordScenario("Chord hold 5s, not strict", 5*time.Second, false),
		chordScenario("Chord, no hold", 0, false),
		inputCaptureScenario(),
	}
}

func inputCaptureScenario() scenario {
	return scenario{"Input capture, 3 buttons", func() (string, error) {
		m := gaba.ShowInputCapture(gaba.InputCaptureOptions{
			Title: "Input capture test",
			Buttons: []gaba.InputCaptureButton{
				{Button: constants.VirtualButtonA, DisplayName: "A Button"},
				{Button: constants.VirtualButtonB, DisplayName: "B Button"},
				{Button: constants.VirtualButtonUp, DisplayName: "D-Pad Up"},
			},
		})
		if m == nil {
			return "", errors.New("no mapping returned")
		}
		return fmt.Sprintf("Keyboard %d, controller buttons %d, controller hats %d\nJoystick buttons %d, axes %d, hats %d\nNot saved",
			len(m.KeyboardMap), len(m.ControllerButtonMap), len(m.ControllerHatMap),
			len(m.JoystickButtonMap), len(m.JoystickAxisMap), len(m.JoystickHatMap)), nil
	}}
}
