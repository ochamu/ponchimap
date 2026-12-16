package d2render

import (
	"encoding/xml"
	"errors"
	"strings"

	"github.com/ochamu/ponchimap/internal/render"
	"github.com/ochamu/ponchimap/internal/view"
)

// D2 rounds the positions, curves the lines and places their labels while
// drawing. Taking the final geometry avoids reimplementing that work, and
// lets the report keep the actual SVG isolated inside an image.
func imageMap(svg []byte, scene *view.Scene) (render.ImageMap, error) {
	var root struct {
		Drawing struct {
			ViewBox string `xml:"viewBox,attr"`
			Groups  []struct {
				Classes string            `xml:"class,attr"`
				Box     *render.Rectangle `xml:"g>rect"`
				Label   *render.Rectangle `xml:"rect"`
				Path    struct {
					D string `xml:"d,attr"`
				} `xml:"path"`
			} `xml:"g"`
		} `xml:"svg"`
	}
	if err := xml.Unmarshal(svg, &root); err != nil {
		return render.ImageMap{}, err
	}
	m := render.ImageMap{ViewBox: root.Drawing.ViewBox}
	for _, g := range root.Drawing.Groups {
		kind, id := partOf(strings.Fields(g.Classes))
		if id == "" {
			continue
		}
		switch {
		case kind == partCard || kind == partGroup:
			if g.Box != nil {
				m.Areas = append(m.Areas, render.Area{ID: id, Rect: g.Box})
			}
		case g.Path.D != "":
			m.Areas = append(m.Areas, render.Area{ID: id, Rect: g.Label, Path: g.Path.D})
		}
	}
	if m.ViewBox == "" || len(m.Areas) != len(scene.Nodes)+len(scene.Edges)+len(scene.Groups) {
		return render.ImageMap{}, errors.New("d2render: incomplete image map")
	}
	return m, nil
}
