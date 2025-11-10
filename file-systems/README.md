# File System Implementation in Go

## Problem Statement

Implement basic file system APIs:
- `mkdir` — Create a new directory in the current location
- `pwd` — Print the current working directory path
- `cd` — Change directory with support for `.`, `..`, absolute and relative paths

**Complexity**
- `mkdir` ✅ Straightforward
- `pwd` ✅ Straightforward
- `cd` ⚠️ More challenging (path parsing, navigation logic)

## Implementation Approach

**Data Structure:**

```
type Directory struct {
	name     string
	parent   *Directory              // Enables upward navigation (..)
	children map[string]*Directory   // O(1) child lookup
}
```

```
type FileSystem struct {
	root    *Directory
	current *Directory
}
```
**Design Decisions**
- Tree structure with parent pointers for bi-directional traversal
- Root directory has empty name and nil parent
- Path resolution supports both absolute (`/home/user`) and relative (`../sibling`) paths

## Key Implementation Details

### `pwd()` — Print Working Directory
Walk up the tree from current to root, collect directory names, then join with `/`.

### `mkdir(name)` — Make Directory
Create a new `Directory` node, initialize its `children` map, and set its `parent` to the current directory.

### `cd(path)` — Change Directory
1. Determine starting point (root for absolute, current for relative)
2. Split path by `/`
3. Handle `.`, `..`, and regular directory names
4. Update current directory only after successful navigation

## Go Language Learnings

### Maps

// Always initialize maps before use
children := make(map[string]*Directory)

// Check if key exists
if child, exists := children["key"]; exists {
	_ = child
}

### String Operations

// strings.Join([]string{"a", "b"}, "/")  // "a/b"

// strings.Split("a/b/c", "/")            // []string{"a", "b", "c"}

// strings.HasPrefix(path, "/")           // true if starts with "/"

// strings.TrimPrefix(path, "/")          // remove leading "/"### Slices

// Prepend element
slice = append([]string{newItem}, slice...)

// Append element
slice = append(slice, newItem)### Control Flow

// No while loop — use for
for condition {
	// loop body
}

// Range over slice
for i, v := range parts {
	_, _ = i, v
}

// Ignore index with underscore
for _, v := range parts {
	_ = v
}

### Error Handling

```
func (fs *FileSystem) cd(path string) error {
	// Return error on failure
	return fmt.Errorf("directory not found: %s", path)
}
```

Caller checks error
```
if err := fs.cd("path"); err != nil {
	// handle error
}
```

## TODO

- [ ] Implement wildcard (`*`) support in `cd`
  - `*` should match `.`, `..`, or any child directory
  - Define matching priority rules

## Running

go run main.go