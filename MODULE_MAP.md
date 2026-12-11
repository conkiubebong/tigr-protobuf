# Module map

## Capabilities

Install `tigr-binformat-0.2.0` first, then `tigr-protobuf` with `daomai install tigr-protobuf`, and import `tigr_protobuf`. Depends on `tigr-binformat` v0.2.0. Verified on Windows x64 and Linux x64. See the [README example](README.md#example).

| Task | Public API | Source |
| --- | --- | --- |
| Write varints, ZigZag, tags, fixed-width values and length-delimited and packed fields into byte lists | `put_varint`, `varint_size`, `zigzag64`, `unzigzag64`, `zigzag32`, `unzigzag32`, `put_tag`, `put_fixed32`, `put_fixed64`, `put_double`, `put_float`, `put_len_bytes`, `field_*_bytes`, `field_packed_*_bytes` | `tigr_protobuf/_wire.tg` |
| Pull-parse a message without copying; skip fields and groups; validate | `PbReader`, `wire_is_valid`, `string_is_valid`, `ERR_*`, `error_name`, `WIRE_*` | `tigr_protobuf/_wire.tg` |
| Split a message into fields, keep unknown fields, re-encode | `PbMessage`, `PbField`, `pb_decode`, `pb_encode`, `pb_field_count`, `pb_has`, `pb_clear`, `pb_unknown_numbers` | `tigr_protobuf/_message.tg` |
| Typed reads by field number, scalars and repeated, embedded messages | `pb_get_*`, `pb_string_ok`, `pb_count_len`, `pb_get_len_at` | `tigr_protobuf/_message.tg` |
| Typed appends | `pb_new`, `pb_add_*`, `pb_dump` | `tigr_protobuf/_message.tg` |
| Version 0.1 string helpers | `encode_varint`, `decode_varint`, `field_varint`, `field_text`, `first_varint`, `first_text` | `tigr_protobuf/_legacy.tg` |

## Source ownership

- `tigr_protobuf/__init__.tg`: public re-exports
- `tigr_protobuf/_wire.tg`: writers, `PbReader`, error codes
- `tigr_protobuf/_message.tg`: `PbMessage`, accessors, builders
- `tigr_protobuf/_legacy.tg`: 0.1 string helpers, unchanged
- `tests/test_protobuf.tg`: known-answer tests; `tests/bench_protobuf.tg`: throughput; `tests/protobuf_probe.tg`: 0.1 probe
- `tests/diff/`: differential harness against Rust prost and Go protobuf (`run_diff.ps1`)

## Dependencies

- `tigr-binformat` v0.2.0: `tigr_protobuf/_wire.tg` and `tigr_protobuf/_message.tg` import `tigr_binformat` (UTF-8 validation and encoding, little-endian integer helpers, 64-bit pattern helpers, hexadecimal and unsigned text).
- Release of 0.1.x had no dependencies; `_legacy.tg` still has none.
