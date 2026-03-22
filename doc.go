// Package rx provides RX encoding and decoding primitives for Go values.
//
// The API is intentionally shaped to feel familiar to encoding/json. Marshal
// and Unmarshal handle whole values, Encoder.Encode and Decoder.Decode add
// stream-oriented helpers for newline-delimited RX values, and ValueAt supports
// direct sparse reads from RX-encoded documents when full decoding is
// unnecessary.
//
// During decode, rx:"name" renames a struct field, rx:"-" ignores a field,
// and unknown object keys are ignored. When multiple struct fields can match an
// object key, exact-case matches beat case-insensitive fallback, tagged fields
// beat untagged fields at the same depth, and duplicate keys overwrite earlier
// scalar field values.
//
// During encode, Marshal and Encoder.Encode honor the same rx tags. A tag of
// rx:"name" renames the emitted object key, rx:"-" skips the field, and
// rx:",omitempty" omits zero-valued fields from the encoded object.
//
// Encoder.Encode writes one RX value followed by a trailing newline so encoded
// values are easy to frame in byte streams. Decoder.Decode trims surrounding
// whitespace before decode, so values written by Encoder.Encode can be read back
// directly by Decoder.Decode.
//
// ValueAt reads a sub-value by slash-delimited path. Paths start with '/', use
// '/' as the segment separator, decode '~1' to '/', and decode '~0' to '~'.
// Array indexes are written as non-negative decimal segments and are treated as
// indexes only when the current value is an array; on objects, the decoded
// segment text is matched as an object key exactly as written. ValueAt returns
// the raw RX bytes for the matched value, so callers can compare the bytes
// directly or pass them to Unmarshal to decode only the targeted sub-value into
// a Go type.
//
// SetAt and broader query or mutation features are not part of the supported v1
// surface.
//
// The null-like literals 'n and 'u behave like null for interface, pointer,
// map, and slice targets. For concrete non-nullable targets, they leave the
// existing Go value unchanged.
package rx
