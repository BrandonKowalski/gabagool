package gabagool

import (
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

// SelectionMessageSettings configures the selection message component.
type SelectionMessageSettings struct {
	// ConfirmButton is the button used to confirm the selection (default: VirtualButtonA)
	ConfirmButton constants.VirtualButton
	// BackButton is the button used to go back/cancel (default: VirtualButtonB)
	BackButton constants.VirtualButton
	// DisableBackButton hides the back button and disables its functionality
	DisableBackButton bool
	// InitialSelection is the index of the initially selected option (default: 0)
	InitialSelection int
	// StatusBar configures the optional status bar in the top-right corner
	StatusBar StatusBarOptions
}

// SelectionMessageResult represents the result of a selection message.
type SelectionMessageResult struct {
	// SelectedIndex is the index of the selected option
	SelectedIndex int
	// SelectedValue is the value of the selected option
	SelectedValue interface{}
}

// SelectionOption represents a selectable option in the selection message.
type SelectionOption struct {
	// DisplayName is the text shown to the user
	DisplayName string
	// Description is optional text that replaces the main message when this option is selected
	Description string
	// Value is the value returned when this option is selected
	Value interface{}
}

// SelectionMessage displays a message with horizontally selectable options.
// The user can navigate options with left/right and confirm with the confirm button.
// Returns ErrCancelled if the user presses the back button.
func SelectionMessage(message string, options []SelectionOption, footerHelpItems []FooterHelpItem, settings SelectionMessageSettings) (*SelectionMessageResult, error) {
	if len(options) == 0 {
		return nil, ErrCancelled
	}
	s := NewSelectionScreen(message, options, footerHelpItems, settings)
	return s.finish(Run(s))
}
