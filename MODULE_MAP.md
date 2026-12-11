# Module map

## Capabilities

Install `tigr-protobuf` with `daomai install tigr-protobuf` and import `tigr_protobuf`. There are no external module dependencies. Release verification covers Windows x64 and Linux x64.

| Task | Public API | Source |
| --- | --- | --- |
| Encode and decode bounded base-128 unsigned varints | `encode_varint`, `decode_varint` | `tigr_protobuf.tg` |
| Build wire-type 0 integer fields and wire-type 2 length-delimited fields | `field_varint`, `field_text` | `tigr_protobuf.tg` |
| Find the first matching field in provided wire data | `first_varint`, `first_text` | `tigr_protobuf.tg` |

A wire string stores one character per byte. Callers supply field numbers and convert external binary or UTF-8 buffers explicitly. Field scans stop at the first match, so validate the full message separately when needed.

See the [consumer example](README.md#install-and-example).

Generated from the current .tg source tree for **tigr-protobuf**.

- Distribution/import identifiers: `tigr_protobuf`

## Source ownership

- `tigr_protobuf.tg`

## Public API

- `tigr_protobuf.tg` — `decode_varint(raw: str, offset: int = 0, limit: int = 10)`
- `tigr_protobuf.tg` — `encode_varint(value: int)`
- `tigr_protobuf.tg` — `field_text(field: int, value: str, max_bytes: int = 1048576)`
- `tigr_protobuf.tg` — `field_varint(field: int, value: int)`
- `tigr_protobuf.tg` — `first_text(raw: str, wanted_field: int, max_bytes: int = 1048576)`
- `tigr_protobuf.tg` — `first_varint(raw: str, wanted_field: int, max_bytes: int = 1048576)`

## Dependencies

- No import edges found.
