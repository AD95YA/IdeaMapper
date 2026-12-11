package ui

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"idea_app/db"
	"idea_app/internal/diaglog"
)

// LevelAccentColor returns depth-graded accent colors for levels 1 through 6.
func LevelAccentColor(level int) color.Color {
	switch level {
	case 1:
		return color.RGBA{R: 6, G: 182, B: 212, A: 255} // Cyan
	case 2:
		return color.RGBA{R: 245, G: 158, B: 11, A: 255} // Amber
	case 3:
		return color.RGBA{R: 16, G: 185, B: 129, A: 255} // Emerald
	case 4:
		return color.RGBA{R: 139, G: 92, B: 246, A: 255} // Violet
	case 5:
		return color.RGBA{R: 244, G: 63, B: 94, A: 255} // Rose
	default:
		return color.RGBA{R: 148, G: 163, B: 184, A: 255} // Slate
	}
}

// OrbitSatellite describes a lightweight satellite node rendered on the pooled radial canvas.
type OrbitSatellite struct {
	ID    string
	Title string
	Kind  string
	Level int
}

// RadialOrbitCanvas renders an interactive, pannable/zoomable 2D radial orbit using GraphicPrimitivePool
// and pre-allocated slices so 60 FPS pan/zoom gestures avoid per-frame heap allocations.
type RadialOrbitCanvas struct {
	widget.BaseWidget
	CenterTitle string
	Satellites  []OrbitSatellite

	// Pooled primitive caches reused across layout passes
	circles     []*canvas.Circle
	lines       []*canvas.Line
	labels      []*canvas.Text
	posBuf      []fyne.Position
	renderObjs  []fyne.CanvasObject
	orbitRing   *canvas.Circle
	container   *fyne.Container
	Zoom        float32
	PanX        float32
	PanY        float32
	lastSize    fyne.Size
	OnZoomReset func()
}

// NewRadialOrbitCanvas constructs a pooled radial orbit diagram.
func NewRadialOrbitCanvas(centerTitle string, satellites []OrbitSatellite) *RadialOrbitCanvas {
	roc := &RadialOrbitCanvas{
		CenterTitle: centerTitle,
		Satellites:  satellites,
		Zoom:        1.0,
		container:   container.NewWithoutLayout(),
		posBuf:      make([]fyne.Position, len(satellites)),
	}
	roc.ExtendBaseWidget(roc)
	roc.rebuildPrimitives()
	return roc
}

func (r *RadialOrbitCanvas) SetOrbitData(centerTitle string, satellites []OrbitSatellite) {
	r.releasePrimitives()
	r.CenterTitle = centerTitle
	r.Satellites = satellites
	if cap(r.posBuf) < len(satellites) {
		r.posBuf = make([]fyne.Position, len(satellites))
	} else {
		r.posBuf = r.posBuf[:len(satellites)]
	}
	r.PanX = 0
	r.PanY = 0
	r.Zoom = 1.0
	r.rebuildPrimitives()
	r.Refresh()
}

func (r *RadialOrbitCanvas) releasePrimitives() {
	pool := GetPrimitivePool()
	for _, c := range r.circles {
		pool.ReleaseCircle(c)
	}
	for _, l := range r.lines {
		pool.ReleaseLine(l)
	}
	for _, t := range r.labels {
		pool.ReleaseText(t)
	}
	r.circles = r.circles[:0]
	r.lines = r.lines[:0]
	r.labels = r.labels[:0]
	r.renderObjs = r.renderObjs[:0]
}

func (r *RadialOrbitCanvas) rebuildPrimitives() {
	pool := GetPrimitivePool()

	if r.orbitRing == nil {
		r.orbitRing = canvas.NewCircle(color.Transparent)
		r.orbitRing.StrokeColor = color.RGBA{R: 100, G: 116, B: 139, A: 110}
		r.orbitRing.StrokeWidth = 1.5
	}
	r.renderObjs = append(r.renderObjs, r.orbitRing)

	// Connectors first so lines appear behind nodes
	for range r.Satellites {
		line := pool.AcquireLine(color.RGBA{R: 148, G: 163, B: 184, A: 160}, 1.5, fyne.Position{}, fyne.Position{})
		r.lines = append(r.lines, line)
		r.renderObjs = append(r.renderObjs, line)
	}

	// Center planet node (index 0)
	centerCol := color.RGBA{R: 59, G: 130, B: 246, A: 255}
	centerCircle := pool.AcquireCircle(centerCol, color.RGBA{R: 255, G: 255, B: 255, A: 200}, 2.0)
	r.circles = append(r.circles, centerCircle)
	r.renderObjs = append(r.renderObjs, centerCircle)

	centerTitle := r.CenterTitle
	if len(centerTitle) > 16 {
		centerTitle = centerTitle[:15] + "…"
	}
	centerTxt := pool.AcquireText(centerTitle, color.White, 12, true)
	centerTxt.Alignment = fyne.TextAlignCenter
	r.labels = append(r.labels, centerTxt)
	r.renderObjs = append(r.renderObjs, centerTxt)

	// Satellite nodes (indices 1..N)
	for _, sat := range r.Satellites {
		acc := LevelAccentColor(sat.Level)
		sc := pool.AcquireCircle(acc, color.White, 1.5)
		r.circles = append(r.circles, sc)
		r.renderObjs = append(r.renderObjs, sc)

		lbl := sat.Title
		if len(lbl) > 14 {
			lbl = lbl[:13] + "…"
		}
		st := pool.AcquireText(lbl, color.White, 10, false)
		st.Alignment = fyne.TextAlignCenter
		r.labels = append(r.labels, st)
		r.renderObjs = append(r.renderObjs, st)
	}

	r.container.Objects = r.renderObjs
}

func (r *RadialOrbitCanvas) layoutPrimitives(size fyne.Size) {
	if size.Width <= 0 || size.Height <= 0 {
		return
	}
	r.lastSize = size
	cx := size.Width/2 + r.PanX
	cy := size.Height/2 + r.PanY

	minDim := float64(size.Width)
	if float64(size.Height) < minDim {
		minDim = float64(size.Height)
	}
	rx := (minDim * 0.34) * float64(r.Zoom)
	ry := (minDim * 0.34) * float64(r.Zoom)

	if r.orbitRing != nil {
		r.orbitRing.Move(fyne.NewPos(cx-float32(rx), cy-float32(ry)))
		r.orbitRing.Resize(fyne.NewSize(float32(rx*2), float32(ry*2)))
	}

	fillRadialPositions(float64(cx), float64(cy), rx, ry, r.posBuf)

	// Center circle + label
	centerR := 34 * r.Zoom
	if centerR < 20 {
		centerR = 20
	}
	if len(r.circles) > 0 {
		r.circles[0].Move(fyne.NewPos(cx-centerR, cy-centerR))
		r.circles[0].Resize(fyne.NewSize(centerR*2, centerR*2))
	}
	if len(r.labels) > 0 {
		r.labels[0].Move(fyne.NewPos(cx-50, cy-8))
		r.labels[0].Resize(fyne.NewSize(100, 18))
	}

	satR := 24 * r.Zoom
	if satR < 14 {
		satR = 14
	}
	for i := range r.Satellites {
		if i >= len(r.posBuf) || i+1 >= len(r.circles) || i+1 >= len(r.labels) || i >= len(r.lines) {
			break
		}
		p := r.posBuf[i]
		r.lines[i].Position1 = fyne.NewPos(cx, cy)
		r.lines[i].Position2 = p
		r.lines[i].Refresh()

		r.circles[i+1].Move(fyne.NewPos(p.X-satR, p.Y-satR))
		r.circles[i+1].Resize(fyne.NewSize(satR*2, satR*2))
		r.circles[i+1].Refresh()

		r.labels[i+1].Move(fyne.NewPos(p.X-45, p.Y+satR+2))
		r.labels[i+1].Resize(fyne.NewSize(90, 16))
		r.labels[i+1].Refresh()
	}
}

// AdjustZoom clamps zoom cleanly between 0.5x and 2.5x.
func (r *RadialOrbitCanvas) AdjustZoom(delta float32) {
	next := r.Zoom + delta
	if next < 0.5 {
		next = 0.5
	} else if next > 2.5 {
		next = 2.5
	}
	if next != r.Zoom {
		r.Zoom = next
		r.layoutPrimitives(r.Size())
	}
}

// ResetViewport resets pan and zoom to default centered state.
func (r *RadialOrbitCanvas) ResetViewport() {
	r.Zoom = 1.0
	r.PanX = 0
	r.PanY = 0
	r.layoutPrimitives(r.Size())
}

// Scrolled handles Desktop/Web mouse-wheel zoom cleanly.
func (r *RadialOrbitCanvas) Scrolled(e *fyne.ScrollEvent) {
	if e == nil {
		return
	}
	if e.Scrolled.DY > 0 {
		r.AdjustZoom(0.1)
	} else if e.Scrolled.DY < 0 {
		r.AdjustZoom(-0.1)
	}
}

// Dragged supports mouse/touch panning of the radial orbit canvas.
func (r *RadialOrbitCanvas) Dragged(e *fyne.DragEvent) {
	if e == nil {
		return
	}
	r.PanX += e.Dragged.DX
	r.PanY += e.Dragged.DY
	r.layoutPrimitives(r.Size())
}

// DragEnd finalizes pan offset.
func (r *RadialOrbitCanvas) DragEnd() {}

func (r *RadialOrbitCanvas) MinSize() fyne.Size {
	return fyne.NewSize(280, 220)
}

func (r *RadialOrbitCanvas) CreateRenderer() fyne.WidgetRenderer {
	return &radialOrbitRenderer{canvas: r}
}

type radialOrbitRenderer struct {
	canvas *RadialOrbitCanvas
}

func (rr *radialOrbitRenderer) Layout(size fyne.Size) {
	rr.canvas.container.Resize(size)
	rr.canvas.layoutPrimitives(size)
}

func (rr *radialOrbitRenderer) MinSize() fyne.Size {
	return rr.canvas.MinSize()
}

func (rr *radialOrbitRenderer) Refresh() {
	rr.canvas.layoutPrimitives(rr.canvas.Size())
	rr.canvas.container.Refresh()
}

func (rr *radialOrbitRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{rr.canvas.container}
}

func (rr *radialOrbitRenderer) Destroy() {
	rr.canvas.releasePrimitives()
}

// BuildRadialOrbitView creates the active-orbit radial mind map visualization with zoom/pan canvas.
func BuildRadialOrbitView(a fyne.App, w fyne.Window) fyne.CanvasObject {
	vbox := container.NewVBox()

	ideas, _ := db.GetAllIdeas()
	memories, _ := db.GetAllMemories()

	if len(ideas) == 0 && len(memories) == 0 {
		return widget.NewLabelWithStyle("No topics available for radial orbit rendering.\nCreate an Idea or Memory to view orbits.", fyne.TextAlignCenter, fyne.TextStyle{Italic: true})
	}

	var options []string
	idMap := make(map[string]struct {
		id   string
		typ  string
		name string
	})

	for _, id := range ideas {
		opt := "💡 " + id.Title
		options = append(options, opt)
		idMap[opt] = struct {
			id   string
			typ  string
			name string
		}{id: id.ID, typ: "Idea", name: id.Title}
	}
	for _, m := range memories {
		opt := "💭 " + m.Title
		options = append(options, opt)
		idMap[opt] = struct {
			id   string
			typ  string
			name string
		}{id: m.ID, typ: "Memory", name: m.Title}
	}

	selectedOpt := options[0]
	orbitCanvas := NewRadialOrbitCanvas("", nil)
	orbitContainer := container.NewVBox()

	zoomOutBtn := widget.NewButton("−", func() { orbitCanvas.AdjustZoom(-0.15) })
	zoomResetBtn := widget.NewButton("Reset", func() { orbitCanvas.ResetViewport() })
	zoomInBtn := widget.NewButton("+", func() { orbitCanvas.AdjustZoom(0.15) })
	canvasControls := container.NewHBox(
		widget.NewLabelWithStyle("Drag to Pan • Scroll/Buttons to Zoom", fyne.TextAlignLeading, fyne.TextStyle{Italic: true}),
		layoutSpacer(),
		zoomOutBtn, zoomResetBtn, zoomInBtn,
	)

	renderOrbit := func(opt string) {
		orbitContainer.Objects = nil
		target := idMap[opt]

		metaList, _ := db.GetMetaDataForParent(target.id, target.typ)
		links, _ := db.GetInterLinksForSource(target.id)

		// Populate pooled radial canvas satellites
		sats := make([]OrbitSatellite, 0, len(metaList)+len(links))
		for _, m := range metaList {
			sats = append(sats, OrbitSatellite{
				ID:    m.ID,
				Title: m.Title,
				Kind:  "MetaData",
				Level: m.Level,
			})
		}
		orbitCanvas.SetOrbitData(target.name, sats)

		centerHeader := widget.NewLabelWithStyle(fmt.Sprintf("🪐 Orbit Center: %s (%s)", target.name, target.typ), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
		openDetailBtn := widget.NewButtonWithIcon("Open Detail View", theme.FolderOpenIcon(), func() {
			if target.typ == "Idea" {
				ShowIdeaDetail(a, w, target.id, nil)
			} else {
				ShowMemoryDetail(a, w, target.id, nil)
			}
		})

		orbitContainer.Add(container.NewHBox(layoutSpacer(), centerHeader, openDetailBtn, layoutSpacer()))
		orbitContainer.Add(canvasControls)
		orbitContainer.Add(orbitCanvas)
		orbitContainer.Add(widget.NewSeparator())

		// Sub-Thoughts (Level 1..6)
		if len(metaList) > 0 {
			orbitContainer.Add(widget.NewLabelWithStyle("Satellite Sub-Thoughts:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
			for idx, m := range metaList {
				sub := m
				angleDeg := float64(idx) * (360.0 / float64(len(metaList)))
				badge := fmt.Sprintf("[L%d • %0.0f°] ", sub.Level, angleDeg)

				subBtn := widget.NewButtonWithIcon(badge+sub.Title, theme.NavigateNextIcon(), func() {
					SafeAction(w, "mindmap.RadialDrill", func() {
						diaglog.Info("ui", "drilling into radial satellite", "metaID", sub.ID, "level", sub.Level)
						drillView := BuildFocusedOrbitView(w, sub, nil)
						GetNavManager(w).Push(NavEntry{
							Title:       sub.Title,
							Breadcrumbs: []string{target.name, fmt.Sprintf("L%d: %s", sub.Level, sub.Title)},
							View:        drillView,
						})
					})
				})
				subBtn.Importance = widget.MediumImportance

				metaInfo := fmt.Sprintf("%d nested sub-items", len(sub.SubMetaData))
				if len(sub.PhotoPaths) > 0 {
					metaInfo += fmt.Sprintf(" • 📷 %d attachments", len(sub.PhotoPaths))
				}
				row := container.NewBorder(nil, nil, nil, widget.NewLabel(metaInfo), subBtn)
				orbitContainer.Add(row)
			}
			orbitContainer.Add(widget.NewSeparator())
		}

		if len(links) > 0 {
			orbitContainer.Add(widget.NewLabelWithStyle("Radiating InterLinks:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
			for _, l := range links {
				link := l
				relName := link.Name
				if relName == "" {
					relName = "Connected to"
				}

				var targetName string
				if link.TargetType == "Idea" {
					if targetIdea, _ := db.GetIdeaByID(link.TargetID); targetIdea != nil {
						targetName = targetIdea.Title
					}
				} else {
					if targetMem, _ := db.GetMemoryByID(link.TargetID); targetMem != nil {
						targetName = targetMem.Title
					}
				}
				if targetName == "" {
					targetName = "(Unknown)"
				}

				linkBtn := widget.NewButton(fmt.Sprintf("──(%s)──➔ [%s] %s", relName, link.TargetType, targetName), func() {
					if link.TargetType == "Idea" {
						ShowIdeaDetail(a, w, link.TargetID, nil)
					} else {
						ShowMemoryDetail(a, w, link.TargetID, nil)
					}
				})
				orbitContainer.Add(linkBtn)
			}
		}

		if len(metaList) == 0 && len(links) == 0 {
			orbitContainer.Add(widget.NewLabelWithStyle("No satellite sub-thoughts or radiating links yet.\nAdd sub-thoughts in Detail View to expand this orbit.", fyne.TextAlignCenter, fyne.TextStyle{Italic: true}))
		}
		orbitContainer.Refresh()
	}

	selectWidget := widget.NewSelect(options, func(opt string) {
		selectedOpt = opt
		renderOrbit(opt)
	})
	selectWidget.SetSelected(selectedOpt)

	topBar := container.NewBorder(
		nil, nil,
		widget.NewLabelWithStyle("Select Focus Topic:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil,
		selectWidget,
	)

	vbox.Add(topBar)
	vbox.Add(orbitContainer)

	return container.NewVScroll(vbox)
}

func fillRadialPositions(centerX, centerY, radiusX, radiusY float64, dst []fyne.Position) {
	count := len(dst)
	if count == 0 {
		return
	}
	step := (2 * math.Pi) / float64(count)
	for i := 0; i < count; i++ {
		angle := float64(i) * step
		dst[i] = fyne.NewPos(
			float32(centerX+radiusX*math.Cos(angle)),
			float32(centerY+radiusY*math.Sin(angle)),
		)
	}
}

// CalculateRadialPositions computes (x,y) coordinates on an ellipse to avoid text overlap.
func CalculateRadialPositions(centerX, centerY, radiusX, radiusY float64, count int) []fyne.Position {
	if count <= 0 {
		return nil
	}
	positions := make([]fyne.Position, count)
	fillRadialPositions(centerX, centerY, radiusX, radiusY, positions)
	return positions
}
