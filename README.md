# rx-go

A Go library for the RX data store format, originally from `https://github.com/creationix/rx`, with an API shaped to feel familiar to `encoding/json`.

Use `rx.Marshal` and `rx.Unmarshal` for whole values, or `rx.ValueAt` to read a specific value from RX data without decoding the entire document.

## Why rx-go

`rx-go` is a Go-first implementation of the RX data store format for developers who want two things:

- familiar marshal and unmarshal APIs for native Go values
- efficient targeted reads from RX-encoded documents when full decoding is unnecessary

The library stays intentionally small and focused. It aims to match reference RX semantics closely while remaining idiomatic for Go users.

## Installation

```bash
go get github.com/cjanietz/rx-go
```

## Quick Start

### Marshal a struct

```go
package main

import (
	"fmt"
	"log"

	"github.com/cjanietz/rx-go"
)

func main() {
	type Person struct {
		Name  string `rx:"name"`
		Title string `rx:"title,omitempty"`
		Admin bool   `rx:"-"`
	}

	data, err := rx.Marshal(Person{Name: "alice", Admin: true})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(data))
}
```

### Unmarshal into a Go value

```go
package main

import (
	"fmt"
	"log"

	"github.com/cjanietz/rx-go"
)

func main() {
	type Person struct {
		Name  string `rx:"name"`
		Admin bool   `rx:"-"`
	}

	var dst Person
	if err := rx.Unmarshal([]byte("alice,5name,4:9"), &dst); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("name=%s admin=%t\n", dst.Name, dst.Admin)
}
```

### Read one value by path

```go
package main

import (
	"fmt"
	"log"

	"github.com/cjanietz/rx-go"
)

func main() {
	type Route struct {
		Title string `rx:"title"`
	}

	data := []byte("projects,8title,5:h/dashboard/projects,j:Eroutes,6:O")

	raw, err := rx.ValueAt(data, "/routes/~1dashboard~1projects")
	if err != nil {
		log.Fatal(err)
	}

	var route Route
	if err := rx.Unmarshal(raw, &route); err != nil {
		log.Fatal(err)
	}

	fmt.Println(route.Title)
}
```

## Core API

| API | Purpose |
| --- | --- |
| `rx.Marshal(v)` | Encode a Go value as RX |
| `rx.Unmarshal(data, &v)` | Decode RX into a Go value |
| `rx.NewEncoder(w).Encode(v)` | Write one RX value followed by a trailing newline |
| `rx.NewDecoder(r).Decode(&v)` | Read and decode RX from an `io.Reader` |
| `rx.ValueAt(data, path)` | Return the raw RX bytes located at a path |

## Struct Tags

`rx-go` supports a small, familiar tag model:

- `rx:"name"` renames a field
- `rx:"-"` ignores a field
- `rx:",omitempty"` omits zero-valued fields during encode

During decode:

- unknown object keys are ignored
- tagged fields take precedence over untagged fields at the same depth
- exact-case matches win over case-insensitive fallback

## Sparse Reads with `ValueAt`

`ValueAt` is useful when you only need one part of an RX document.

```text
RX document
    |
    +--> ValueAt(..., "/some/path")
              |
              +--> raw RX bytes
                        |
                        +--> Unmarshal only that fragment
```

This is useful for:

- large documents where only one sub-value matters
- routing and metadata lookups
- partial inspection before deciding what to decode

### Path Rules

Paths are slash-delimited:

- paths start with `/`
- `/` separates segments
- `~1` decodes to `/`
- `~0` decodes to `~`
- numeric segments are treated as array indexes only when the current value is an array

Examples:

- `/name`
- `/items/0/title`
- `/routes/~1dashboard~1projects/title`

`ValueAt` returns the raw RX bytes for the matched value. You can compare those bytes directly or pass them to `rx.Unmarshal`.

## Streaming

`Encoder` and `Decoder` provide stream-oriented helpers around the same core APIs.

`Encoder.Encode` writes one RX value followed by a newline, which makes it easy to frame values in a byte stream. `Decoder.Decode` trims surrounding whitespace before decoding, so values written by `Encoder.Encode` can be read back directly.

## Current Scope

`rx-go` is currently focused on read-oriented RX support for Go:

- marshal native Go values to RX
- unmarshal RX into native Go values
- read sub-values by path with `ValueAt`

Out of scope for the current supported surface:

- broad query-language features
- mutation APIs
- `SetAt`-style document updates

## Compatibility Goals

This library implements the RX data store format originally published at `https://github.com/creationix/rx` and is based on the reference implementation in `.external/rx`.

Project goals:

- stay close to reference RX semantics
- provide an idiomatic Go API
- keep the public surface small and predictable
- make compatibility testable through examples and vectors

## Development

```bash
go test ./...
```

Useful places to start in the repository:

- `doc.go` for package-level behavior
- `api.go` for the public API
- `example_encode_test.go` for encode examples
- `example_decode_test.go` for decode examples
- `example_path_test.go` for path-read examples
