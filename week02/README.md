# Week 2: Book Catalog

The catalog uses a slice to keep books in the order they were added. It uses a map to find a book by ID in one step and to reject duplicate IDs. The map stores only the position in the slice, so every book exists in one place and the data cannot disagree.

## A4: Catalog vs SliceCatalog
For 100,000 books, `Catalog` is faster at finding by ID because it needs one map lookup. `SliceCatalog` may have to check all 100,000 books one by one.

## Run
    go run .
