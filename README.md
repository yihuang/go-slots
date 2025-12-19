# go-slots

Utilities to compute EVM storage slots following Solidity's storage layout specification. Designed to help write EVM stateful precompiles in Go.

## Features

- Basic field types (uint/int, bool, address, bytesN)
- Dynamic types (dynamic arrays, bytes, string)
- Mappings (single and nested)
- Struct storage layout
- Value encoding/decoding for storage

## Installation

```bash
go get github.com/yihuang/go-slots/pkg/slots
```

## Quick Start

```go
import "github.com/yihuang/go-slots/pkg/slots"

// Create storage layout
layout := slots.NewLayout()
layout.AddVariable("totalSupply", slots.BasicType{Name: "uint256", SizeBits: 256})
layout.AddVariable("owner", slots.BasicType{Name: "address", SizeBits: 160})

// Compute mapping slot
mappingStorage := slots.NewMappingStorage(
    big.NewInt(2),
    slots.BasicType{Name: "address", SizeBits: 160},
    slots.BasicType{Name: "uint256", SizeBits: 256},
)

var addr [20]byte
slot, _ := mappingStorage.GetSlot(addr)
```

## Documentation

See [pkg/slots/README.md](./pkg/slots/README.md) for detailed documentation.

## References

* [Solidity Storage Layout](https://docs.soliditylang.org/en/latest/internals/layout_in_storage.html)
* [go-abi](https://github.com/yihuang/go-abi)
