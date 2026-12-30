// Package zigh3 is a cgo binding for the batch and parallel API of zig-h3,
// through the libzig_h3 C ABI shim (src/cabi.zig).
//
// Coordinates are in degrees; the library works in radians.
package zigh3

/*
#cgo LDFLAGS: -lzig_h3
#include <stddef.h>
#include <stdint.h>

typedef struct { double lat; double lng; } zig_h3_latlng;

extern size_t zig_h3_latlng_to_cell_batch(const zig_h3_latlng *points, size_t n, int32_t res, uint64_t *out);
extern size_t zig_h3_latlng_to_cell_batch_parallel(const zig_h3_latlng *points, size_t n, int32_t res, uint64_t *out, size_t threads);
extern size_t zig_h3_cell_to_latlng_batch(const uint64_t *cells, size_t n, zig_h3_latlng *out);
extern size_t zig_h3_cell_to_latlng_batch_parallel(const uint64_t *cells, size_t n, zig_h3_latlng *out, size_t threads);
extern size_t zig_h3_grid_disk_batch(const uint64_t *origins, size_t n, int32_t k, size_t stride, uint64_t *out);
extern size_t zig_h3_grid_disk_batch_parallel(const uint64_t *origins, size_t n, int32_t k, size_t stride, uint64_t *out, size_t threads);
extern int64_t zig_h3_max_grid_disk_size(int32_t k);
extern const char *zig_h3_version(void);
*/
import "C"

import "math"

// LatLng is a point in degrees.
type LatLng struct {
	Lat float64
	Lng float64
}

const (
	degToRad = math.Pi / 180
	radToDeg = 180 / math.Pi
)

// failed is what the library returns (-1 as size_t) when a batch call errors.
const failed = ^C.size_t(0)

// Version returns the version of the loaded library.
func Version() string { return C.GoString(C.zig_h3_version()) }

// MaxGridDiskSize returns the largest number of cells in a disk of radius k.
func MaxGridDiskSize(k int) (int, bool) {
	n := C.zig_h3_max_grid_disk_size(C.int32_t(k))
	if n < 0 {
		return 0, false
	}
	return int(n), true
}

// LatLngToCellBatch converts points to cells at resolution res. It returns
// one cell per point (0 where conversion failed) and the number that succeeded.
func LatLngToCellBatch(points []LatLng, res int) ([]uint64, int) {
	return toCells(points, res, 1)
}

// LatLngToCellBatchParallel is LatLngToCellBatch on up to threads OS threads.
func LatLngToCellBatchParallel(points []LatLng, res, threads int) ([]uint64, int) {
	return toCells(points, res, threads)
}

func toCells(points []LatLng, res, threads int) ([]uint64, int) {
	out := make([]uint64, len(points))
	if len(points) == 0 {
		return out, 0
	}
	in := make([]C.zig_h3_latlng, len(points))
	for i, p := range points {
		in[i] = C.zig_h3_latlng{lat: C.double(p.Lat * degToRad), lng: C.double(p.Lng * degToRad)}
	}
	n := C.size_t(len(points))
	cells := (*C.uint64_t)(&out[0])
	var ok C.size_t
	if threads > 1 {
		ok = C.zig_h3_latlng_to_cell_batch_parallel(&in[0], n, C.int32_t(res), cells, C.size_t(threads))
	} else {
		ok = C.zig_h3_latlng_to_cell_batch(&in[0], n, C.int32_t(res), cells)
	}
	if ok == failed {
		return out, 0
	}
	return out, int(ok)
}

// CellToLatLngBatch returns the centre of each cell and the number that
// decoded. Pass valid cells: the library does not reject every invalid index
// (0 decodes to a coordinate).
func CellToLatLngBatch(cells []uint64) ([]LatLng, int) {
	return toCenters(cells, 1)
}

// CellToLatLngBatchParallel is CellToLatLngBatch on up to threads OS threads.
func CellToLatLngBatchParallel(cells []uint64, threads int) ([]LatLng, int) {
	return toCenters(cells, threads)
}

func toCenters(cells []uint64, threads int) ([]LatLng, int) {
	out := make([]LatLng, len(cells))
	if len(cells) == 0 {
		return out, 0
	}
	raw := make([]C.zig_h3_latlng, len(cells))
	n := C.size_t(len(cells))
	in := (*C.uint64_t)(&cells[0])
	var ok C.size_t
	if threads > 1 {
		ok = C.zig_h3_cell_to_latlng_batch_parallel(in, n, &raw[0], C.size_t(threads))
	} else {
		ok = C.zig_h3_cell_to_latlng_batch(in, n, &raw[0])
	}
	if ok == failed {
		return nil, 0
	}
	for i, p := range raw {
		out[i] = LatLng{Lat: float64(p.lat) * radToDeg, Lng: float64(p.lng) * radToDeg}
	}
	return out, int(ok)
}

// GridDiskBatch computes the disk of radius k around every origin. The disk for
// origins[i] is disks[i*stride : (i+1)*stride], padded with zeros. ok is false
// if k is invalid or the library call failed.
func GridDiskBatch(origins []uint64, k int) (disks []uint64, stride int, ok bool) {
	return gridDisks(origins, k, 1)
}

// GridDiskBatchParallel is GridDiskBatch on up to threads OS threads.
func GridDiskBatchParallel(origins []uint64, k, threads int) (disks []uint64, stride int, ok bool) {
	return gridDisks(origins, k, threads)
}

func gridDisks(origins []uint64, k, threads int) ([]uint64, int, bool) {
	stride, valid := MaxGridDiskSize(k)
	if !valid {
		return nil, 0, false
	}
	out := make([]uint64, len(origins)*stride)
	if len(origins) == 0 {
		return out, stride, true
	}
	n := C.size_t(len(origins))
	in := (*C.uint64_t)(&origins[0])
	disks := (*C.uint64_t)(&out[0])
	var done C.size_t
	if threads > 1 {
		done = C.zig_h3_grid_disk_batch_parallel(in, n, C.int32_t(k), C.size_t(stride), disks, C.size_t(threads))
	} else {
		done = C.zig_h3_grid_disk_batch(in, n, C.int32_t(k), C.size_t(stride), disks)
	}
	if done == failed {
		return nil, 0, false
	}
	return out, stride, true
}
