package md3e

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormAndOverlayScopesSurviveSixteenOtherWindows(t *testing.T) {
	for range 16 {
		var services ui.Services
		other := ui.NewTester(func(c *ui.Context) {
			services = c.Services()
			ui.Box(c)
		}, 32, 32)
		other.Frame()
		formFieldScopes.push(services, false)
		overlayScopes.push(services, overlayBuildScope{exiting: true})
		t.Cleanup(func() {
			formFieldScopes.pop(services)
			overlayScopes.pop(services)
		})
	}

	var fieldFound, fieldError, overlayExiting, inheritedExit, idleExiting bool
	childOpen := true
	var outer, inner overlayChildTracker
	tt := ui.NewTester(func(c *ui.Context) {
		withFormFieldScope(c, true, func() {
			fieldFound, fieldError = inFormFieldScope(c)
		})
		withExitingOverlay(c, true, func() {
			overlayExiting = inExitingOverlay(c)
			withOverlayOwner(c, &inner, false, func() {
				inheritedExit = inExitingOverlay(c)
			})
		})
		idleExiting = inExitingOverlay(c)
		withOverlayOwner(c, &outer, false, func() {
			withOverlayOwner(c, &inner, false, func() {
				registerChildOverlayOpen(c, &childOpen)
			})
		})
		ui.Box(c)
	}, 32, 32)
	tt.Frame()
	if !fieldFound || !fieldError {
		t.Error("FormField lost its validation scope")
	}
	if !overlayExiting || !inheritedExit || idleExiting {
		t.Errorf("overlay exit state: direct=%t inherited=%t outside=%t", overlayExiting, inheritedExit, idleExiting)
	}
	if len(outer.childOpens) != 1 || len(inner.childOpens) != 1 {
		t.Error("nested overlay did not register with both owners")
	}
	outer.clearAll()
	if childOpen {
		t.Error("closing the outer overlay did not clear the child")
	}
}
