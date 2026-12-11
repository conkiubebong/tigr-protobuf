# tigr-protobuf

Pure Tigr Protocol Buffers wire primitives, informed by Rust `prost` and Go
protobuf implementations. The module provides bounded varint and
length-delimited field encoding/decoding without a runtime dependency.

## Capabilities

Install `tigr-protobuf` with `daomai install tigr-protobuf` and import `tigr_protobuf`. There are no external module dependencies. Release verification covers Windows x64 and Linux x64.

| Task | Public API | Source |
| --- | --- | --- |
| Encode and decode bounded base-128 unsigned varints | `encode_varint`, `decode_varint` | `tigr_protobuf.tg` |
| Build wire-type 0 integer fields and wire-type 2 length-delimited fields | `field_varint`, `field_text` | `tigr_protobuf.tg` |
| Find the first matching field in provided wire data | `first_varint`, `first_text` | `tigr_protobuf.tg` |

A wire string stores one character per byte. Callers supply field numbers and convert external binary or UTF-8 buffers explicitly. Field scans stop at the first match, so validate the full message separately when needed.

## Install and example

```sh
daomai install tigr-protobuf
```

The distribution exposes `tigr_protobuf.tg` as `tigr_protobuf`. Save this as `app.tg` and run `daomai run app.tg`:

```tigr
from tigr_protobuf import field_text, field_varint, first_text, first_varint

message = field_varint(1, 150) + field_text(2, "Tigr")
assert first_varint(message, 1) == 150
print(first_text(message, 2))
```

The example prints `Tigr`. The caller supplies field numbers and wire types. Wire strings use one character per byte inside these helpers. Convert external UTF-8 or binary buffers explicitly rather than assuming the wire string's UTF-8 encoding is a protobuf byte stream.

```sh
daomai run --strict --path . tests/protobuf_probe.tg
daomai build tests/protobuf_probe.tg --path . --release -o protobuf-probe
```

Licensed under [MIT](LICENSE).

## API reference

Import each function with `from tigr_protobuf import <name>`.

| API | Behavior |
| --- | --- |
| `encode_varint(value)` | Encode a nonnegative Tigr integer as base-128 wire characters. Negative input returns `""`. |
| `decode_varint(raw, offset=0, limit=10)` | Read a varint starting at a zero-based wire character offset. Return `[value, next_offset]` on success or `[-1, offset]` on detected invalid input. |
| `field_varint(field, value)` | Encode the wire-type-0 tag and nonnegative value. Return `""` for an invalid field number or value. |
| `field_text(field, value, max_bytes=1048576)` | Encode a wire-type-2 tag, length and wire string. Return `""` if the field number is invalid or the value exceeds the limit. |
| `first_varint(raw, wanted_field, max_bytes=1048576)` | Scan for the first matching wire-type-0 value. Return `-1` if absent or a framing error is detected before the match. |
| `first_text(raw, wanted_field, max_bytes=1048576)` | Scan for the first matching wire-type-2 payload. A missing field, detected framing error and empty payload all return `""`. |

The scans skip supported fields of other types and return at the first match. Use them for field extraction, with separate validation if your application must check the entire message.


## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

