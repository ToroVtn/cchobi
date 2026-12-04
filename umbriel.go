package main

// The desktop, as the umbriel compositor tells it with its own CLI: where the windows are, and
// focusing one.

import (
	"encoding/json"
	"os/exec"
)

type umbrielWindow struct {
	ID        string
	AppID     string `json:"app_id"`
	Title     string
	Output    string
	X, Y      int
	W, H      int
	Floating  bool
	Visible   bool
	Minimized bool
}

type umbrielOutput struct {
	Name       string
	Enabled    bool
	UsableArea struct{ X, Y, Width, Height int } `json:"usable_area"`
}

func umbrielJSON(what string, into any) {
	out, _ := exec.Command("umbriel", what, "--json").Output()
	json.Unmarshal(out, into)
}

func umbrielWindows() (all []umbrielWindow) {
	umbrielJSON("windows", &all)
	return all
}

// umbrielLayout: the windows on screen, floating ones last (above the tiled ones), and each
// output's usable area. Its scrolling layout keeps off-screen columns at coordinates past their
// output's edge (even inside the next output), so each window is cut down to its own output.
func umbrielLayout() (windows, areas []rect) {
	var outputs []umbrielOutput
	umbrielJSON("outputs", &outputs)
	return umbrielRects(umbrielWindows(), outputs)
}

func umbrielRects(wins []umbrielWindow, outputs []umbrielOutput) (windows, areas []rect) {
	area := map[string]rect{}
	for _, o := range outputs {
		if u := o.UsableArea; o.Enabled {
			area[o.Name] = rect{u.X, u.Y, u.Width, u.Height}
			areas = append(areas, area[o.Name])
		}
	}
	for _, floating := range []bool{false, true} {
		for _, w := range wins {
			a, ok := area[w.Output]
			if !ok || w.Floating != floating || !w.Visible || w.Minimized {
				continue
			}
			x0, y0 := max(w.X, a.x), max(w.Y, a.y)
			x1, y1 := min(w.X+w.W, a.x+a.w), min(w.Y+w.H, a.y+a.h)
			if x1 > x0 && y1 > y0 {
				windows = append(windows, rect{x0, y0, x1 - x0, y1 - y0})
			}
		}
	}
	return windows, areas
}

func umbrielFocus(project string, vscode bool) bool {
	wins := umbrielWindows()
	titles, classes := make([]string, len(wins)), make([]string, len(wins))
	for i, w := range wins {
		titles[i], classes[i] = w.Title, w.AppID
	}
	i := pickWindow(titles, classes, project, vscode)
	return i >= 0 && exec.Command("umbriel", "msg", "window-focus", wins[i].ID).Run() == nil
}
