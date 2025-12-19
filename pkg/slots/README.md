# go-slots: EVM Storage Slot Computation

A Go library for computing EVM storage slots according to Solidity's storage layout rules.

## Features

- **Basic Types**: Support for uint/int, bool, address, bytesN
- **Dynamic Types**: Dynamic arrays, bytes, string
- **Mappings**: Single and nested mappings with proper key encoding
- **Structs**: Storage layout computation for structs
- **Storage Layout**: Calculate variable positions and storage size

## Installation

```bash
go get github.com/yihuang/go-slots/pkg/slots
```

## Usage

### Basic Storage Layout

```go
import "github.com/yihuang/go-slots/pkg/slots"

// Create a storage layout
layout := slots.NewLayout()

// Add variables
uint256 := slots.BasicType{Name: "uint256", SizeBits: 256, Signed: false}
address := slots.BasicType{Name: "address", SizeBits: 160, Signed: false}

layout.AddVariable("totalSupply", uint256)
layout.AddVariable("owner", address)

// Get slot information
slot, ok := layout.GetSlot("totalSupply")
// slot.Position = 0, slot.Type = uint256
```

### Mappings

```go
mappingSlot := big.NewInt(2)
keyType := slots.BasicType{Name: "address", SizeBits: 160, Signed: false}
valueType := slots.BasicType{Name: "uint256", SizeBits: 256, Signed: false}

storage := slots.NewMappingStorage(mappingSlot, keyType, valueType)

var addr [20]byte
copy(addr[:], []byte("testaddr1234567890"))

slot, err := storage.GetSlot(addr)
// slot = keccak256(abi.encode(addr, mappingSlot))
```

### Dynamic Arrays

```go
arraySlot := big.NewInt(3)
elementType := slots.BasicType{Name: "uint256", SizeBits: 256, Signed: false}

layout := slots.NewDynamicArrayLayout(arraySlot, elementType)

lengthSlot := layout.GetLengthSlot()  // Slot containing array length
element0Slot := layout.GetElementSlot(0)  // keccak256(arraySlot) + 0
element1Slot := layout.GetElementSlot(1)  // keccak256(arraySlot) + 1
```

### Value Encoding/Decoding

```go
// Encode values for storage
value := big.NewInt(123456789)
encoded := slots.EncodeUint(value)  // 32-byte array

// Decode values from storage
decoded := slots.DecodeUint(encoded)

// Booleans
encodedBool := slots.EncodeBool(true)
decodedBool := slots.DecodeBool(encodedBool)

// Addresses
var addr [20]byte
encodedAddr := slots.EncodeAddress(addr)
decodedAddr := slots.DecodeAddress(encodedAddr)
```

## Storage Layout Rules

The library follows Solidity's storage layout rules:

1. **Static variables**: Stored sequentially starting from slot 0
2. **Mappings**: `keccak256(abi.encode(key, mappingSlot))`
3. **Dynamic arrays**: Length at `arraySlot`, elements at `keccak256(arraySlot) + index`
4. **Bytes/string**:
   - Fixed: Data in slot (right-aligned)
   - Dynamic: Length at `slot`, data at `keccak256(slot)`
5. **Structs**: Fields packed according to alignment rules

## Type System

The library defines a type system that mirrors Solidity:

- `BasicType`: uint/int, bool, address
- `BytesType`: bytesN (fixed) or bytes/string (dynamic)
- `ArrayType`: Fixed-size array
- `DynamicArrayType`: Dynamically-sized array
- `MappingType`: Mapping
- `StructType`: Struct with named fields

## Testing

Run the tests:

```bash
go test ./pkg/slots/...
```

## References

- [Solidity Documentation: Storage Layout](https://docs.soliditylang.org/en/latest/internals/layout_in_storage.html)
- [Ethereum Yellow Paper](https://ethereum.github.io/yellowpaper/paper.pdf)