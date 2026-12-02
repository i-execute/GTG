# TL codec reference vectors

Constructor CRC32 is IEEE CRC32 over the canonical declaration with the explicit constructor marker removed and no terminating semicolon.

| Declaration | Constructor ID |
| --- | ---: |
| `boolTrue = Bool` | `997275b5` |
| `boolFalse = Bool` | `bc799737` |
| `error code:int text:string = Error` | `c4b9f9bb` |
| `rpc_error error_code:int error_message:string = RpcError` | `2144ca19` |

The Layer 233 `error` value with `code=400` and `text="bad"` encodes to:

```text
bbf9b9c49001000003626164
```

The constructor is little-endian on the wire. The string starts with byte length `03` and needs no trailing alignment bytes because its header plus payload is four bytes.
