package main

import (
	"fmt"
	"time"
	"strconv"

	hook "github.com/robotn/gohook"
	"github.com/go-vgo/robotgo"
	"github.com/rivo/tview"
)

func main() {
	delay, rightClick := tui()
	fmt.Println("Press F8 to start and F9 to stop.")
	clicking := false
	evChan := hook.Start()
	defer hook.End()

	for ev := range evChan {
		// F9 to start
		if ev.Kind == hook.KeyDown && ev.Keycode == 66 {
			clicking = true
			go func () {
				for clicking {
					time.Sleep(time.Duration(delay) * time.Millisecond)
					mouseButton := "left"
					if rightClick {
						mouseButton = "right"
					}
					robotgo.MouseClick(mouseButton, false)
				}		
			}()

		}

		// F8 to stop
		if ev.Kind == hook.KeyDown && ev.Keycode == 67 {
			clicking = false
		}
	}
}

func tui() (int, bool) {
	app := tview.NewApplication()
	var delay int
	var checked bool
	// Declare form first
	form := tview.NewForm()

	// Add items afterwards
	form.AddInputField("Enter Delay:", "", 10, tview.InputFieldInteger, nil).
		AddCheckbox("Use Right Click?", false, nil).
		AddButton("OK", func() {
			// Now form is in scope
			input := form.GetFormItem(0).(*tview.InputField).GetText()
			ms, _ := strconv.Atoi(input)
			delay = ms

			checked = form.GetFormItem(1).(*tview.Checkbox).IsChecked()

			app.Stop()
		})

	form.SetBorder(true).SetTitle("Autoclicker").SetTitleAlign(tview.AlignCenter)

	if err := app.SetRoot(form, true).SetFocus(form).Run(); err != nil {
		panic(err)
	}
	return delay, checked
}