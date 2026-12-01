package md3e

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestNumberInputTypingArrowsHoldClampAndFormScope(t *testing.T) {
	val := math.NaN()
	errMsg := "Out of policy"
	readOnly := false
	disabled := false
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		Form(c.Key("form"), func() {
			FormField(c.Key("ff"), "Interval", func() {
				NumberInput(c.Key("ni"), &val, 10, 100, 0.5, NumberInputOptions{
					Variant:   TextFieldOutlined,
					Suffix:    "ms",
					ReadOnly:  readOnly,
					Disabled:  disabled,
					OnChanged: func(float64) { changes++ },
				})
			}, FieldOptions{Error: errMsg})
		})
	}, 420, 220)
	tt.Frame()

	// NaN initial value is sanitized inside [10, 100].
	if math.IsNaN(val) || val < 10 || val > 100 {
		t.Fatalf("initial sanitized val = %v, want in [10, 100]", val)
	}

	// Step buttons increment/decrement and respect bounds.
	if err := tt.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	tt.Frame()
	if val != 10.5 || changes != 1 {
		t.Fatalf("after Increase: val=%v changes=%d, want 10.5, 1", val, changes)
	}

	// Hold-to-repeat increments past initial delay (400ms + 2*80ms).
	incBtn, ok := tt.AccessByRole(ui.RoleButton, "Increase")
	if !ok {
		t.Fatal("Increase button missing")
	}
	ix, iy := incBtn.Bounds.X+incBtn.Bounds.W/2, incBtn.Bounds.Y+incBtn.Bounds.H/2
	tt.Press(ix, iy)
	tt.Advance(600 * time.Millisecond)
	tt.Release(ix, iy)
	tt.Advance(200 * time.Millisecond)
	if val <= 11.0 {
		t.Fatalf("hold-to-repeat did not step repeatedly: val=%v", val)
	}

	// Direct typing valid number updates immediately; out-of-range reverts on blur.
	tf, ok := tt.AccessByRole(ui.RoleTextField, "Interval")
	if !ok {
		t.Fatal("Interval RoleTextField missing (FormField label inheritance failed)")
	}
	if !tf.Invalid {
		t.Fatal("expected FormField error to mark NumberInput Invalid")
	}
	errMsg = ""
	tt.Frame()
	tf, _ = tt.AccessByRole(ui.RoleTextField, "Interval")
	if tf.Invalid {
		t.Fatal("clearing FormField error did not clear Invalid")
	}

	tt.ClickAt(tf.Bounds.X+tf.Bounds.W/2, tf.Bounds.Y+tf.Bounds.H/2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("42.5")
	tt.Frame()
	if val != 42.5 {
		t.Fatalf("typing 42.5 set val=%v, want 42.5", val)
	}

	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if val != 43.0 {
		t.Fatalf("KeyUp from 42.5 set val=%v, want 43", val)
	}

	// Typing out-of-range "999" does not push 999 into *value and formats back on blur.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("999")
	tt.Frame()
	if val != 43.0 {
		t.Fatalf("out-of-range typing mutated val=%v, want 43", val)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tf, _ = tt.AccessByRole(ui.RoleTextField, "Interval")
	if tf.Value != "43.0" {
		t.Fatalf("blur did not restore formatted value 43.0, got %q", tf.Value)
	}

	// ReadOnly and Disabled block modifications.
	readOnly = true
	tt.Frame()
	tt.Click("Decrease")
	tt.Frame()
	if val != 43.0 {
		t.Fatalf("ReadOnly NumberInput mutated val=%v", val)
	}

	readOnly = false
	disabled = true
	tt.Frame()
	tt.Click("Decrease")
	tt.Frame()
	if val != 43.0 {
		t.Fatalf("Disabled NumberInput mutated val=%v", val)
	}
}

func TestStepperButtonsKeyboardRTLBoundsAndReduceMotion(t *testing.T) {
	val := 500.0 // out-of-bounds initial value should clamp to hi=10
	rtl := false
	disabled := false
	readOnly := false
	changes := 0

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})

	tt := ui.NewTester(func(c *ui.Context) {
		dir := ui.LeftToRight
		if rtl {
			dir = ui.RightToLeft
		}
		ThemeScope(c, th, func() {
			ui.Box(c).Fill().Direction(dir).Children(func() {
				Stepper(c.Key("st"), &val, 0, 10, 1, StepperOptions{
					Label:     "Copies",
					ShowValue: true,
					Disabled:  disabled,
					ReadOnly:  readOnly,
					OnChanged: func(float64) { changes++ },
				})
			})
		}).Fill()
	}, 320, 120)
	tt.Frame()

	if val != 10 {
		t.Fatalf("out-of-bounds initial val=%v, want 10", val)
	}
	stNode, ok := tt.AccessByRole(ui.RoleStepper, "Copies")
	if !ok {
		t.Fatal("RoleStepper 'Copies' missing from accessibility tree")
	}
	if stNode.Max != 10 || stNode.Now != 10 || stNode.Step != 1 {
		t.Fatalf("stepper range = [%v..%v] now=%v step=%v, want max=10 now=10 step=1", stNode.Min, stNode.Max, stNode.Now, stNode.Step)
	}

	// Focus and step with keyboard Home / Up / End / RTL Left.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if val != 0 {
		t.Fatalf("KeyHome val=%v, want 0", val)
	}
	tt.Key(0, ui.KeyUp)
	if val != 1 {
		t.Fatalf("KeyUp val=%v, want 1", val)
	}

	// RTL: KeyLeft is forth (+1), KeyRight is back (-1).
	rtl = true
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if val != 2 {
		t.Fatalf("RTL KeyLeft val=%v, want 2", val)
	}
	tt.Key(0, ui.KeyRight)
	if val != 1 {
		t.Fatalf("RTL KeyRight val=%v, want 1", val)
	}
	rtl = false
	tt.Frame()

	// Click Decrease / Increase buttons.
	if err := tt.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	if val != 2 {
		t.Fatalf("after Increase click val=%v, want 2", val)
	}

	// ReadOnly blocks keyboard & buttons.
	readOnly = true
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	if val != 2 {
		t.Fatalf("ReadOnly Stepper mutated on KeyEnd: val=%v", val)
	}
	readOnly = false
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	if val != 2 {
		t.Fatalf("Disabled Stepper mutated on KeyEnd: val=%v", val)
	}

	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ReduceMotion Stepper left pending frames")
	}
	if changes == 0 {
		t.Fatal("expected Stepper OnChanged callbacks to fire")
	}
}

func TestNumberInputFiniteRangeAtExtremeMagnitudes(t *testing.T) {
	value := math.NaN()
	const lo, hi = 1e308, math.MaxFloat64
	tt := ui.NewTester(func(c *ui.Context) {
		NumberInput(c, &value, lo, hi, 0.1, NumberInputOptions{Label: "Large number"})
	}, 440, 120)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "Large number")
	if !ok || value != lo || field.Now != lo {
		t.Fatalf("NaN fallback produced value=%g accessible value=%g (found=%v), want %g", value, field.Now, ok, lo)
	}
	value = 0
	tt.Frame()
	if value != lo {
		t.Fatalf("out-of-range value clamped to %g, want %g", value, lo)
	}
}

func TestStepperSaturatesOverflowAndSupportsSmallSteps(t *testing.T) {
	t.Run("overflow in either direction", func(t *testing.T) {
		const limit = math.MaxFloat64
		value := 0.75 * limit
		var changedTo float64
		tt := ui.NewTester(func(c *ui.Context) {
			Stepper(c, &value, -limit, limit, 0.75*limit, StepperOptions{
				Label:     "Extremes",
				OnChanged: func(v float64) { changedTo = v },
			})
		}, 320, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyUp)
		node, ok := tt.AccessByRole(ui.RoleStepper, "Extremes")
		if value != limit || changedTo != limit || !ok || node.Now != limit {
			t.Errorf("increase produced value=%g callback=%g accessible value=%g (found=%v), want %g", value, changedTo, node.Now, ok, limit)
		}
		value = -0.75 * limit
		tt.Frame()
		tt.Key(0, ui.KeyDown)
		if value != -limit || changedTo != -limit {
			t.Errorf("decrease produced value=%g callback=%g, want %g", value, changedTo, -limit)
		}
		if tt.FramePending() {
			t.Fatal("ReduceMotion Stepper has a pending frame")
		}
	})

	t.Run("fraction below twelve decimal places", func(t *testing.T) {
		const step = 1e-15
		var value float64
		tt := ui.NewTester(func(c *ui.Context) {
			Stepper(c, &value, 0, 3*step, step, StepperOptions{Label: "Fine step"})
		}, 320, 100)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyUp)
		if value != step {
			t.Fatalf("increase produced %g, want %g", value, step)
		}
	})

	t.Run("decimal endpoints", func(t *testing.T) {
		value := math.NaN()
		tt := ui.NewTester(func(c *ui.Context) {
			Stepper(c, &value, 0.07, 0.29, 0.01)
		}, 320, 100)
		tt.Key(0, ui.KeyTab)
		if value != 0.07 {
			t.Errorf("NaN fallback produced %g, want 0.07", value)
		}
		tt.Key(0, ui.KeyEnd)
		if value != 0.29 {
			t.Errorf("End produced %g, want 0.29", value)
		}
	})
}
