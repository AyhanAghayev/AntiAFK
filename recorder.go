package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	hook "github.com/robotn/gohook"
	"github.com/go-vgo/robotgo"
	"github.com/rivo/tview"
)

type RecordedEvent struct {
	Kind    string        `json:"kind"`
	X       int           `json:"x"`
	Y       int           `json:"y"`
	Keycode uint16        `json:"keycode"`
	Time    time.Duration `json:"time"`
}

var keyMap = map[uint16]string{
	30: "a", 48: "b", 46: "c", 32: "d", 18: "e", 33: "f",
	34: "g", 35: "h", 23: "i", 36: "j", 37: "k", 38: "l",
	50: "m", 49: "n", 24: "o", 25: "p", 16: "q", 19: "r",
	31: "s", 20: "t", 22: "u", 47: "v", 17: "w", 45: "x",
	21: "y", 44: "z", 57: "space", 28: "enter", 14: "backspace",
	1: "esc",
}

var eventKindMap = map[uint8]string{
	hook.MouseMove: "MouseMove",
	hook.MouseDown: "MouseDown",
	hook.MouseUp:   "MouseUp",
	hook.KeyDown:   "KeyDown",
	hook.KeyUp:     "KeyUp",
}

func main() {
	fmt.Println("F8: start, F9: stop, F10: loop replay, F11: replay from save, F12: replay once")
	fmt.Print("Provide a name for the recording: ")
	var recordingName string
	fmt.Scanf("%s", &recordingName)

	evChan := hook.Start()
	defer hook.End()

	recording := make([]RecordedEvent, 0, 1500) // preallocate
	recordingMode := false
	lastTime := time.Now()

	for ev := range evChan {

		// Start recording (F8 / Keycode 66)
		if ev.Kind == hook.KeyDown && ev.Keycode == 66 {
			fmt.Println("Started recording.")
			recording = recording[:0]
			recordingMode = true
			lastTime = time.Now()
		}

		// Stop recording (F9 / Keycode 67)
		if ev.Kind == hook.KeyDown && ev.Keycode == 67 {
			fmt.Println("Stopped recording.")
			saveRecording(recording, recordingName)
			recordingMode = false
		}

		// Open replay selection (F11 / Keycode 87)
		if ev.Kind == hook.KeyDown && ev.Keycode == 87 {
			openReplayMenu()
		}

		// Loop replay (F10 / Keycode 68)
		if ev.Kind == hook.KeyDown && ev.Keycode == 68 {
			fmt.Println("Replaying in a loop. Press Ctrl+C to stop.")
			rec := loadRecording(recordingName)
			for {
				replay(rec)
			}
		}

		// Single replay (F12 / Keycode 88)
		if ev.Kind == hook.KeyDown && ev.Keycode == 88 {
			fmt.Println("Replay started.")
			rec := loadRecording(recordingName)
			replay(rec)
		}

		// Recording events
		if recordingMode {
			if _, ok := eventKindMap[ev.Kind]; ok {
				delay := time.Since(lastTime)
				lastTime = time.Now()
				recording = append(recording, RecordedEvent{
					Kind:    eventKindMap[ev.Kind],
					X:       int(ev.X),
					Y:       int(ev.Y),
					Keycode: ev.Keycode,
					Time:    delay,
				})
			}
		}
	}
}

// saveRecording writes events to disk (compact JSON)
func saveRecording(recordings []RecordedEvent, name string) {
	file, err := os.Create(fmt.Sprintf("./replays/%s.json", name))
	if err != nil {
		panic(err)
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	if err := enc.Encode(recordings); err != nil {
		panic(err)
	}
}

// loadRecording reads events from disk
func loadRecording(name string) []RecordedEvent {
	file, err := os.Open(fmt.Sprintf("./replays/%s.json", name))
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var events []RecordedEvent
	if err := json.NewDecoder(file).Decode(&events); err != nil {
		panic(err)
	}
	return events
}

// replay plays events with accurate timing
func replay(events []RecordedEvent) {
	if len(events) == 0 {
		return
	}
	start := time.Now()
	for _, ev := range events {
		time.Sleep(ev.Time)
		switch ev.Kind {
		case "MouseDown":
			robotgo.MouseClick("left", false)
		case "MouseMove":
			robotgo.MoveMouse(ev.X, ev.Y)
		case "KeyDown":
			if keyStr, ok := keyMap[ev.Keycode]; ok {
				robotgo.KeyTap(keyStr)
			}
		}
		start = start.Add(ev.Time)
	}
}

// openReplayMenu shows a tview list of saved recordings
func openReplayMenu() {
	app := tview.NewApplication()
	list := tview.NewList()
	entries, err := os.ReadDir("./replays")
	if err != nil {
		fmt.Println("Failed to read ./replays:", err)
		return
	}

	for i, entry := range entries {
		entryName := entry.Name()
		
		list.AddItem(entryName, "", rune('0'+i), func() {
			rec := loadRecording(strings.TrimSuffix(entryName, ".json"))
			app.Stop()
			replay(rec)
		})
	}

	list.AddItem("Quit", "Exit menu", 'q', func() {
		app.Stop()
	})

	if err := app.SetRoot(list, true).SetFocus(list).Run(); err != nil {
		panic(err)
	}
}
