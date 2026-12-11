# tigr-protobuf

Protocol Buffers wire format for Tigr over byte lists (`list[int]`, each element 0..255): varints,
ZigZag, fixed32/fixed64, length-delimited fields, packed repeated fields, groups, unknown-field
preservation, strict limits, and a schema-light message API. No dependency except `tigr-binformat`.

Version 0.2.0 replaces the 0.1 string helpers as the main API. They still work (see
[Migration](#migration-from-01)).

## Capabilities

Install with `daomai install tigr-binformat-0.2.0` and then `daomai install tigr-protobuf` (installs do not pull dependencies) and import
`tigr_protobuf`. Verified on Windows x64 and Linux x64.

| Task | Public API |
| --- | --- |
| Write varints, ZigZag, tags, fixed32/64, doubles, floats, length-delimited fields, packed repeated fields into a list | `put_varint`, `zigzag64`, `put_tag`, `field_*_bytes`, `field_packed_*_bytes` |
| Pull-parse any message without copying: fields, skip, groups, embedded messages | `PbReader` (`next`, `read_varint`, `read_fixed32`, `read_fixed64`, `read_len`, `skip`), `wire_is_valid` |
| Split a message into fields, keep unknown fields, re-encode | `pb_decode`, `pb_encode`, `PbMessage`, `PbField` |
| Read typed values by field number (proto3 rules) | `pb_get_varint`, `pb_get_int32`, `pb_get_uint32`, `pb_get_sint32`, `pb_get_sint64`, `pb_get_bool`, `pb_get_fixed32`, `pb_get_sfixed32`, `pb_get_fixed64`, `pb_get_double`, `pb_get_float`, `pb_get_bytes`, `pb_get_string`, `pb_string_ok`, `pb_get_message`, `pb_get_repeated_messages` |
| Read repeated fields, packed or not | `pb_get_repeated_varints`, `pb_get_repeated_int32`, `pb_get_repeated_sint64`, `pb_get_repeated_fixed32`, `pb_get_repeated_fixed64`, `pb_get_repeated_doubles`, `pb_get_repeated_floats`, `pb_get_repeated_strings` |
| Build messages | `pb_new`, `pb_add_varint`, `pb_add_sint`, `pb_add_bool`, `pb_add_fixed32`, `pb_add_fixed64`, `pb_add_double`, `pb_add_float`, `pb_add_bytes`, `pb_add_string`, `pb_add_message`, `pb_add_group`, `pb_add_packed_*` |
| 0.1 string helpers (unchanged) | `encode_varint`, `decode_varint`, `field_varint`, `field_text`, `first_varint`, `first_text` |

## Example

```tigr
import tigr_protobuf as pb

m = pb.pb_new()
pb.pb_add_varint(m, 1, 150)
pb.pb_add_string(m, 2, "testing")
pb.pb_add_varint(m, 3, -1)                    # negative int32/int64: ten-byte varint
pb.pb_add_packed_varints(m, 4, [3, 270, 86942])
wire = pb.pb_encode(m)                        # 08 96 01 12 07 ... : list[int]

got = pb.pb_decode(wire)
assert got.err == 0
print(pb.pb_get_string(got, 2))               # testing
print(pb.pb_get_int32(got, 3))                # -1
print(len(pb.pb_get_repeated_varints(got, 4)))  # 3
```

`daomai run app.tg` after `daomai install tigr-protobuf`. Run the example's lower layer directly with
the reader:

```tigr
r = pb.PbReader(wire, 0, len(wire))
while r.next():
    if r.field == 1 and r.wire == pb.WIRE_VARINT:
        print(r.read_varint())
    else:
        r.skip()
assert r.err == 0
```

## Design

The 0.1 module worked on `str`: it could not carry NUL or bytes above 127 faithfully, had no negative
numbers, and found fields by scanning. The wire format is bytes, so everything is a byte list now.

* **Sans-IO.** `PbReader` is a cursor over `data[start:end]` fed by the caller; it allocates nothing and
  never copies. `read_len` reports a span so an embedded message is parsed by another `PbReader` over the
  same list (zero-copy, the idea of `bytes::Bytes`).
* **64-bit patterns.** A Tigr `int` is signed 64-bit. `uint64`, `int64` and `fixed64` travel as the same
  64 bits; `tigr_binformat.u64_to_text` prints a pattern as unsigned. `int32` is the low 32 bits sign
  extended, so the ten-byte encoding of a negative `int32` decodes correctly and is what is written.
* **Schema-light.** No `.proto` compiler: `pb_decode` splits a message into `PbField`s and the caller names
  the type at the read (`pb_get_sint64(msg, 5)`), as generated code would. Because the message is the list
  of wire fields, unknown fields survive `pb_encode` for free (Go keeps unknown fields the same way; prost
  drops them). Varints are re-written minimally, so the bytes are identical unless the input used
  non-minimal varints.
* **Proto3 semantics.** The last occurrence of a scalar wins; repeated numeric fields accept the packed and
  the unpacked form mixed; an embedded message that appears twice is merged (`pb_get_message`) while
  `pb_get_repeated_messages` returns each occurrence; a field whose wire type does not fit the requested
  type is ignored, not an error. `pb_string_ok` implements the proto3 UTF-8 requirement for `string`.
* **No exceptions.** Failures are `err` codes (`ERR_TRUNCATED`, `ERR_VARINT`, `ERR_WIRE_TYPE`,
  `ERR_FIELD_NUMBER`, `ERR_LENGTH`, `ERR_GROUP`, `ERR_DEPTH`, `ERR_LIMIT`, `ERR_TYPE`); `error_name(code)`
  gives text. The fields read before an error stay available.
* **Strict limits** (all configurable): start-group nesting `max_depth` = 100, input `max_bytes` = 256 MiB,
  `max_fields` = 4 194 304. Every length is checked against the remaining input before use, field numbers
  must be 1..536870911, wire types 6 and 7 are rejected, a varint is at most 10 bytes with the tenth byte 0
  or 1, a start group needs its matching end group. Non-minimal varints are accepted, as Go and prost do.
* **Groups** are skipped safely and preserved: a group field keeps its body and is written back with its
  end tag.

## API reference

Field numbers are 1..536870911. All `put_*`/`field_*_bytes` functions append to the list you pass.

### Writers

| API | Behavior |
| --- | --- |
| `put_varint(out, v)` / `varint_size(v)` | Base-128 varint of a 64-bit pattern (negative: 10 bytes) / its size. |
| `zigzag64(n)`, `unzigzag64(u)`, `zigzag32(n)`, `unzigzag32(u)` | ZigZag mapping. |
| `put_tag(out, field, wire)` | Field key. |
| `put_fixed32`, `put_fixed64`, `put_double`, `put_float`, `put_len_bytes` | Raw values (little-endian). |
| `field_varint_bytes`, `field_int32_bytes`, `field_sint_bytes`, `field_bool_bytes`, `field_fixed32_bytes`, `field_fixed64_bytes`, `field_double_bytes`, `field_float_bytes`, `field_len_bytes` | Key plus value. |
| `field_packed_varints_bytes`, `field_packed_sints_bytes`, `field_packed_fixed32_bytes`, `field_packed_fixed64_bytes`, `field_packed_doubles_bytes`, `field_packed_floats_bytes` | Packed repeated field; nothing for an empty list. |

### Reader

| API | Behavior |
| --- | --- |
| `PbReader(data, start, end)` | Cursor; fields `pos`, `end`, `err`, `field`, `wire`, `span_start`, `span_end`, `max_depth`. |
| `r.next() -> bool` | Read the next field key; False at the end or on error (check `r.err`). |
| `r.read_varint()`, `read_fixed32()`, `read_fixed64()` | Value of the current field; a wrong wire type sets `ERR_TYPE`. |
| `r.read_len() -> int` | Length of a length-delimited value; payload is `data[span_start:span_end]`. |
| `r.skip() -> bool` | Skip the current value, including a whole group (span then covers the group body). |
| `wire_is_valid(data, max_depth=100) -> int` | `ERR_*` code (0 valid) for a message at wire level. |

### Message

| API | Behavior |
| --- | --- |
| `pb_decode(data, max_depth=100, max_bytes=268435456, max_fields=4194304) -> PbMessage` | Split into fields; `msg.err`, `msg.fields`; shares `data` until the first modification. |
| `pb_encode(msg) -> list[int]` | Serialise in field order. |
| `pb_has`, `pb_field_count`, `pb_clear`, `pb_unknown_numbers(msg, known)` | Inspect and edit. |
| `pb_get_*` | Typed reads, see the table above; absent gives the default (0, empty, False). |
| `pb_add_*` | Typed appends. A decoded message is copied before the first append. |
| `pb_dump(msg)` | Text form for debugging. |

## Limits and performance

Measured with the DaoMai 0.2.4 native release build on Windows x64 (one core):

| Workload | Throughput |
| --- | --- |
| `pb_decode` of 2000 nested rows (106 KB) plus `pb_get_repeated_messages` and two field reads | about 27 MB/s |
| `pb_encode` of a decoded 106 KB message | about 68 MB/s |
| packed `uint64` decode, 100 000 values (332 KB), via `pb_get_repeated_varints` | about 88 MB/s (26 M values/s) |

`tests/bench_protobuf.tg` reproduces them.

## Test

```sh
daomai run --path . --path ../tigr-binformat tests/test_protobuf.tg       # known answers, 94 checks
powershell -NoProfile -ExecutionPolicy Bypass -File tests/diff/run_diff.ps1   # differential
```

The known-answer test covers the protobuf encoding guide's vectors, varint and ZigZag boundaries,
proto3 semantics, groups, every error code and limits. The differential run (needs Rust and Go) builds a
proto3 message `Everything` with 23 fields of every scalar type, nested and packed repeated, generates
3000 cases and 5193 mutated raw inputs, and compares byte for byte with Rust `prost` 0.14.6 and Go
`google.golang.org/protobuf` 1.36.12, in both directions and for accept/reject decisions: 0 mismatches
(the only differences are documented in `tests/diff`: the group recursion limit, 100 in Tigr and prost, 10000
in Go; `-0.0` which prost omits; and signalling float32 NaN, which Go quiets). Linux x64 was verified with
the same known-answer tests cross-built with `--target linux-x64` and run in WSL Debian.

## Migration from 0.1

Nothing was removed. The six string functions are unchanged and are re-exported from the package; they keep
their limits (a string holds one character per byte, no negative numbers, first match only). New code should
use the byte-list API above. The module is now a package (`tigr_protobuf/__init__.tg`) and depends on
`tigr-binformat` v0.2.0; the import name is the same.

## Origin

Implemented from the Protocol Buffers encoding specification
(https://protobuf.dev/programming-guides/encoding/). Behavior was checked against, and no code was copied
from, Rust `prost` 0.14.6 (Apache-2.0) and Go `google.golang.org/protobuf` 1.36.12 (BSD-3-Clause), which are
used by the differential tests only. See [MODULE_MAP.md](MODULE_MAP.md) for the source layout.

Licensed under [MIT](LICENSE).
