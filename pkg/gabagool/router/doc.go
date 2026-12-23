// Package router provides screen navigation with explicit data flow.
//
// Router uses explicit input/output types for each screen and a centralized
// transition function for all routing logic. This makes data flow traceable
// and avoids hidden global state.
//
// # Basic Usage
//
//	// Define screen identifiers as typed constants
//	const (
//	    ScreenList router.Screen = iota
//	    ScreenDetail
//	)
//
//	// Define input/output types for each screen
//	type ListInput struct {
//	    Items  []Item
//	    Resume *ListResume // nil if fresh, populated if returning
//	}
//
//	type ListResult struct {
//	    Action   ListAction
//	    Selected *Item
//	    Input    ListInput   // the input this screen was opened with
//	    Resume   *ListResume // position state for back navigation
//	}
//
//	type DetailInput struct {
//	    Item *Item
//	}
//
//	// Create and configure router
//	r := router.New()
//
//	r.Register(ScreenList, func(input any) (any, error) {
//	    in := input.(ListInput)
//	    return listScreen(in), nil
//	})
//
//	r.Register(ScreenDetail, func(input any) (any, error) {
//	    in := input.(DetailInput)
//	    return detailScreen(in), nil
//	})
//
//	r.OnTransition(func(from router.Screen, result any, stack *router.Stack) (router.Screen, any) {
//	    switch from {
//	    case ScreenList:
//	        res := result.(ListResult)
//	        if res.Action == ActionSelected {
//	            // Push current state for back navigation
//	            stack.Push(from, res.Input, res.Resume)
//	            return ScreenDetail, DetailInput{Item: res.Selected}
//	        }
//	    case ScreenDetail:
//	        if entry := stack.Pop(); entry != nil {
//	            // Restore with resume state
//	            in := entry.Input.(ListInput)
//	            in.Resume = entry.Resume.(*ListResume)
//	            return entry.Screen, in
//	        }
//	    }
//	    return router.ScreenExit, nil
//	})
//
//	err := r.Run(ScreenList, ListInput{Items: items})
//
// # Resume State
//
// Screens can return resume state (like scroll position) that gets stored
// on the stack when navigating forward. The transition function receives only
// the screen's result, so the result must also carry the input to push. When
// navigating back, the transition function copies the resume state into the
// screen's input, allowing it to restore position.
//
// The Resume field should be nil for stateless screens (dialogs, confirmations).
package router
