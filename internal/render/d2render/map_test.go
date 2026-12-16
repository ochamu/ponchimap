package d2render

import (
	"testing"

	"github.com/ochamu/ponchimap/internal/render"
)

func TestImageMapHasOneTargetPerCardGroupAndLine(t *testing.T) {
	scene := sampleScene()
	for _, opts := range []render.Options{withELK, withTALA} {
		t.Run(string(opts.Engine), func(t *testing.T) {
			opts.WithMap = true
			m := draw(t, scene, opts).Map
			seen := map[string]bool{}
			for _, area := range m.Areas {
				if seen[area.ID] {
					t.Errorf("more than one target for %s", area.ID)
				}
				seen[area.ID] = true
				if area.Rect == nil || area.Rect.Width <= 0 || area.Rect.Height <= 0 {
					t.Errorf("missing box or label of %s", area.ID)
				}
				switch area.ID {
				case "e1", "e2", "e3", "e4":
					if area.Path == "" {
						t.Errorf("%s is only clickable at the label", area.ID)
					}
				case "bd1", "core", "api", "db", "files", "mail", "watch":
					if area.Path != "" {
						t.Errorf("%s is a box but has a path", area.ID)
					}
				default:
					t.Errorf("unexpected target %q", area.ID)
				}
			}
			if m.ViewBox == "" || len(seen) != 11 {
				t.Errorf("expected a view box and eleven targets, got %q, %v", m.ViewBox, seen)
			}
		})
	}
}
