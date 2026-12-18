package pages

import (
	"math"
	"slices"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 0.1 }

func TestCoverGrowsWithTheWindowHeight(t *testing.T) {
	for _, c := range []struct{ w, h, size float32 }{
		{1280, 800, 487.2 * 800 / 900},
		{1440, 900, 487.2},
		{1920, 1080, 487.2 * 1080 / 900},
		{2560, 1440, 487.2 * 1440 / 900},
	} {
		if got := newFlowMetrics(c.w, c.h).size; !near(got, c.size) {
			t.Errorf("%vx%v: the cover is %v, want %v", c.w, c.h, got, c.size)
		}
	}
	// A narrow window sizes it by its width, and not below 0.45.
	if got := newFlowMetrics(390, 900).size; !near(got, 487.2*0.5) {
		t.Errorf("390 wide: the cover is %v", got)
	}
	if got := newFlowMetrics(100, 100).size; !near(got, 487.2*0.45) {
		t.Errorf("tiny: the cover is %v", got)
	}
}

func TestCoversAtTheSides(t *testing.T) {
	m := newFlowMetrics(1440, 900)
	for _, c := range []struct {
		d    float32
		want flowPose
	}{
		{0, flowPose{0, 0, 0, 0, 0.24}},
		{0.5, flowPose{210, 372.5, 37.5, 0.04, 0.23}},
		{-1, flowPose{-420, 745, -75, 0.08, 0.22}},
		{3, flowPose{750, 745, 75, 0.24, 0.18}},
		{-8, flowPose{-1575, 745, -75, 0.48, 0.12}},
	} {
		p := m.pose(c.d)
		if !near(p.x, c.want.x) || !near(p.z, c.want.z) || !near(p.angle, c.want.angle) ||
			!near(p.shade, c.want.shade) || !near(p.reflection, c.want.reflection) {
			t.Errorf("pose(%v) = %+v, want %+v", c.d, p, c.want)
		}
	}
	// The covers far out are not made.
	if !m.shown(m.pose(3), 1440) || m.shown(m.pose(12), 1440) {
		t.Error("the third cover should show and the twelfth not")
	}
	// The front cover is seen square, the others narrower.
	l, r := m.edges(m.pose(0))
	if !near(r-l, m.size) {
		t.Errorf("the front cover is %v wide", r-l)
	}
	if l, r := m.edges(m.pose(1)); r-l >= m.size/3 {
		t.Errorf("a side cover is %v wide", r-l)
	}
}

func TestCoverflowListsSongsByFile(t *testing.T) {
	newest := []*model.Track{{ID: "/m/b.m4a"}, {ID: "/m/c.m4a"}, {ID: "/m/a.m4a"}}
	var got []string
	for _, tr := range byFile(newest) {
		got = append(got, tr.ID)
	}
	if want := []string{"/m/a.m4a", "/m/b.m4a", "/m/c.m4a"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if newest[0].ID != "/m/b.m4a" {
		t.Error("byFile sorted the library's own list")
	}
}
