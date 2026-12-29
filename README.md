# zig-h3

[Uber's H3](https://h3geo.org/) hexagonal grid for Zig. Turn a latitude and longitude into a hexagon ID, then ask what is next to it, what contains it, or which hexagons cover an area.

The `h3` module is a Zig API over the official `libh3` v4.1.0 C library, covering all 70 public v4 functions. A second, pure-Zig implementation lives beside it and is tested against the C results ([how they differ](docs/internals/pure-zig-vs-libh3.md)).

## Install

With Zig 0.16.0:

```sh
zig fetch --save=h3 https://github.com/SMC17/zig-h3/archive/refs/tags/v1.4.1.tar.gz
```

In `build.zig`:

```zig
const h3 = b.dependency("h3", .{
    .target = target,
    .optimize = optimize,
});
exe.root_module.addImport("h3", h3.module("h3"));
```

The first build downloads `libh3` from Uber's release tag, checks its hash and compiles it. Later builds use the cache.

## Quickstart

```zig
const std = @import("std");
const h3 = @import("h3");

pub fn main() !void {
    // Statue of Liberty, resolution 9.
    const point = h3.LatLng.fromDegrees(40.6892, -74.0445);
    const cell = try h3.latLngToCell(point, 9);

    var buf: [17]u8 = undefined;
    const hex = try h3.h3ToString(cell, &buf);
    std.debug.print("cell: {s}\n", .{hex});
    std.debug.print("resolution: {d}\n", .{h3.getResolution(cell)});
    std.debug.print("base cell: {d}\n", .{h3.getBaseCellNumber(cell)});
    std.debug.print("pentagon: {}\n", .{h3.isPentagon(cell)});

    // Walk the k=1 ring.
    var ring: [7]h3.H3Index = undefined;
    try h3.gridDisk(cell, 1, &ring);
    for (ring, 0..) |neighbor, i| {
        if (neighbor == h3.H3_NULL) continue;
        std.debug.print("ring[{d}]: distance {d}\n", .{
            i,
            try h3.gridDistance(cell, neighbor),
        });
    }
}
```

## What you can do with it

| You want | Call |
| --- | --- |
| The cell for a point, and back | `latLngToCell`, `cellToLatLng`, `cellToBoundary` |
| Neighbours and paths | `gridDisk`, `gridDistance`, `gridPathCells` |
| Zoom in and out | `cellToParent`, `cellToChildren`, `compactCells` |
| Cover a polygon | `polygonToCells`, `cellsToMultiPolygon` |
| Edges, vertices, areas | `cellsToDirectedEdge`, `cellToVertex`, `cellAreaKm2` |
| Many points at once | `latLngToCellBatch` and its `Parallel` variant ([batch API](docs/reference/batch-api.md)) |

Angles are radians. Use `LatLng.fromDegrees` at the edges of your program. C error codes come back as Zig errors, and `h3.raw` exposes the C functions directly.

Start with the [quickstart tutorial](docs/tutorials/01-zig-quickstart.md). There are also [Python, Rust, Node, Go and C bindings](docs/bindings/).

## Check it

```sh
zig build test      # 211/211, includes cross-checks against libh3
zig build bench
bash tools/coverage-check.sh   # 70 / 70 public functions reachable
```

[BENCH.md](BENCH.md) has the measurements and the machine they came from. [BAKEOFF.md](BAKEOFF.md) compares this with using `libh3` directly. One difference no table fixes: `libh3` is used in production at large scale, and I know of no production user of this binding.

## More

[API stability](API_STABILITY.md) · [Changelog](CHANGELOG.md) · [Status](STATUS.md) · [Contributing](CONTRIBUTING.md) · License: AGPL-3.0 (`libh3` is Apache-2.0)
