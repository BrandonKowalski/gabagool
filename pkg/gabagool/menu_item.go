package gabagool

import "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"

type MenuItem = ui.MenuItem

// ListResult is the standardized return type for the List component
type ListResult struct {
	Items           []MenuItem
	Selected        []int      // Indices of selected items (always a slice, even for single selection)
	Action          ListAction // The action taken when exiting (Selected or Triggered)
	VisiblePosition int        // Position of first selected item relative to VisibleStartIndex (for scroll restoration)
}
