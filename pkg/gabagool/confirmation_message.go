package gabagool

import (
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

// MessageOptions configures the confirmation message dialog.
type MessageOptions struct {
	ImagePath     string                  // Optional image to display above the message
	ConfirmButton constants.VirtualButton // Button to confirm (default: A)
	CancelButton  constants.VirtualButton // Button to cancel (default: B)
	StatusBar     StatusBarOptions        // Status icons configuration
}

// ConfirmationResult represents the result of a confirmation message.
type ConfirmationResult struct {
	Confirmed bool
}

// ConfirmationMessage displays a confirmation dialog.
// Returns ErrCancelled if the user cancels or presses the cancel button.
func ConfirmationMessage(message string, footerHelpItems []FooterHelpItem, options MessageOptions) (*ConfirmationResult, error) {
	s := NewConfirmationScreen(message, footerHelpItems, options)
	defer s.Close()
	return s.finish(Run(s))
}
