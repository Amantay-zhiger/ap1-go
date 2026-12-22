# Week 2: Book Catalog in Go

Catalog uses a slice (`books`) to preserve insertion order and return safe copies via `All()`.
A map (`byID`) indexes book IDs to their slice positions for fast lookups and duplicate checks.
Storing indices instead of copies prevents slice and map data from drifting out of sync.