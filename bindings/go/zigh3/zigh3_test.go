package zigh3

import (
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

const nycRes9 = uint64(0x892a1072b5bffff)

var nyc = LatLng{Lat: 40.6892, Lng: -74.0445}

func randomPoints(n int) []LatLng {
	r := rand.New(rand.NewSource(1))
	out := make([]LatLng, n)
	for i := range out {
		out[i] = LatLng{Lat: r.Float64()*178 - 89, Lng: r.Float64()*358 - 179}
	}
	return out
}

func TestVersion(t *testing.T) {
	if v := Version(); len(strings.Split(v, ".")) != 3 {
		t.Fatalf("version %q", v)
	}
}

func TestMaxGridDiskSize(t *testing.T) {
	if n, ok := MaxGridDiskSize(3); !ok || n != 37 {
		t.Fatalf("got %d %v", n, ok)
	}
	if _, ok := MaxGridDiskSize(-1); ok {
		t.Fatal("negative k accepted")
	}
}

func TestKnownCell(t *testing.T) {
	cells, ok := LatLngToCellBatch([]LatLng{nyc}, 9)
	if ok != 1 || cells[0] != nycRes9 {
		t.Fatalf("got %#x, %d", cells[0], ok)
	}
}

func TestCentreIsNearInput(t *testing.T) {
	centres, ok := CellToLatLngBatch([]uint64{nycRes9})
	if ok != 1 || math.Abs(centres[0].Lat-nyc.Lat) > 0.01 || math.Abs(centres[0].Lng-nyc.Lng) > 0.01 {
		t.Fatalf("got %+v, %d", centres[0], ok)
	}
}

func TestEmptyInput(t *testing.T) {
	cells, ok := LatLngToCellBatchParallel(nil, 9, 4)
	centres, ok2 := CellToLatLngBatch(nil)
	disks, stride, ok3 := GridDiskBatch(nil, 1)
	if len(cells)+ok+len(centres)+ok2+len(disks) != 0 || stride != 7 || !ok3 {
		t.Fatal("empty input not handled")
	}
}

func TestParallelMatchesSerial(t *testing.T) {
	points := randomPoints(4096)
	a, okA := LatLngToCellBatch(points, 9)
	b, okB := LatLngToCellBatchParallel(points, 9, 8)
	if okA != len(points) || okB != okA || !slices.Equal(a, b) {
		t.Fatal("cells differ")
	}
	c, _ := CellToLatLngBatch(a)
	d, _ := CellToLatLngBatchParallel(a, 8)
	if !slices.Equal(c, d) {
		t.Fatal("centres differ")
	}
}

func TestGridDisk(t *testing.T) {
	origins, _ := LatLngToCellBatch(randomPoints(256), 7)
	a, stride, okA := GridDiskBatch(origins, 2)
	b, _, okB := GridDiskBatchParallel(origins, 2, 8)
	if !okA || !okB || stride != 19 || !slices.Equal(a, b) {
		t.Fatal("disks differ")
	}
	nycDisk, s, ok := GridDiskBatch([]uint64{nycRes9}, 1)
	if !ok || s != 7 || !slices.Contains(nycDisk, nycRes9) {
		t.Fatal("origin missing from its own disk")
	}
}

func TestInvalidInputs(t *testing.T) {
	cells, ok := LatLngToCellBatch([]LatLng{{Lat: math.NaN(), Lng: 0}}, 9)
	if ok != 0 || cells[0] != 0 {
		t.Fatalf("NaN point gave %#x, %d", cells[0], ok)
	}
	if _, _, ok := GridDiskBatch([]uint64{nycRes9}, -1); ok {
		t.Fatal("negative k accepted")
	}
}

func TestRoundtrip10k(t *testing.T) {
	cells, ok := LatLngToCellBatchParallel(randomPoints(10_000), 9, 8)
	centres, ok2 := CellToLatLngBatchParallel(cells, 8)
	again, ok3 := LatLngToCellBatchParallel(centres, 9, 8)
	if ok != 10_000 || ok2 != ok || ok3 != ok || !slices.Equal(cells, again) {
		t.Fatal("roundtrip changed cells")
	}
}
