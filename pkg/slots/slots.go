package slots

import (
	"crypto/sha256"
	"math/big"
)

// Slot represents a storage slot in EVM
type Slot struct {
	Position *big.Int // The slot position (0-indexed)
	Type     Type     // The type stored in this slot
}

// ComputeSlot computes the storage slot for a variable at position `pos` in a contract
func ComputeSlot(pos uint64, t Type) Slot {
	return Slot{
		Position: new(big.Int).SetUint64(pos),
		Type:     t,
	}
}

// ComputeMappingSlot computes the storage slot for a mapping key
// According to Solidity spec: slot = keccak256(abi.encode(key, mappingSlot))
func ComputeMappingSlot(mappingSlot *big.Int, key []byte) *big.Int {
	// Prepare data: key + mappingSlot (both padded to 32 bytes)
	data := make([]byte, 64)

	// Copy key (should already be 32 bytes padded)
	if len(key) > 32 {
		key = key[:32]
	}
	copy(data[32-len(key):32], key)

	// Copy mappingSlot (big-endian 32 bytes)
	mappingSlotBytes := mappingSlot.Bytes()
	if len(mappingSlotBytes) > 32 {
		mappingSlotBytes = mappingSlotBytes[:32]
	}
	copy(data[64-len(mappingSlotBytes):], mappingSlotBytes)

	// Compute keccak256 hash
	hash := sha256.Sum256(data)
	return new(big.Int).SetBytes(hash[:])
}

// ComputeArraySlot computes the storage slot for an array element
func ComputeArraySlot(arraySlot *big.Int, index uint64, elementType Type) *big.Int {
	// For fixed-size arrays, elements are stored at arraySlot + index * elementSize/32
	elementSlots := elementType.Size() / 32
	if elementType.Size()%32 != 0 {
		elementSlots++
	}
	offset := new(big.Int).SetUint64(index * elementSlots)
	return new(big.Int).Add(arraySlot, offset)
}

// ComputeDynamicArraySlot computes the storage slot for a dynamic array element
func ComputeDynamicArraySlot(arraySlot *big.Int, index uint64) *big.Int {
	// For dynamic arrays, the slot stores the length
	// Elements are stored at keccak256(arraySlot) + index
	slotHash := sha256.Sum256(arraySlot.Bytes())
	baseSlot := new(big.Int).SetBytes(slotHash[:])
	return new(big.Int).Add(baseSlot, new(big.Int).SetUint64(index))
}

// ComputeBytesSlot computes the storage slot for bytes/string data
func ComputeBytesSlot(dataSlot *big.Int, isDynamic bool) *big.Int {
	if !isDynamic {
		// Fixed-size bytesN are stored directly in the slot
		return dataSlot
	}

	// Dynamic bytes/string: slot stores length, data starts at keccak256(slot)
	slotHash := sha256.Sum256(dataSlot.Bytes())
	return new(big.Int).SetBytes(slotHash[:])
}

// PackValue packs a value into 32 bytes for storage
func PackValue(value []byte) [32]byte {
	var result [32]byte
	if len(value) > 32 {
		value = value[:32]
	}
	copy(result[32-len(value):], value)
	return result
}

// UnpackValue unpacks a 32-byte storage value
func UnpackValue(data [32]byte) []byte {
	// Find first non-zero byte
	start := 0
	for start < 32 && data[start] == 0 {
		start++
	}
	return data[start:]
}

// EncodeUint encodes a uint256 value for storage
func EncodeUint(value *big.Int) [32]byte {
	return PackValue(value.Bytes())
}

// DecodeUint decodes a uint256 value from storage
func DecodeUint(data [32]byte) *big.Int {
	return new(big.Int).SetBytes(UnpackValue(data))
}

// EncodeBool encodes a boolean value for storage
func EncodeBool(value bool) [32]byte {
	var result [32]byte
	if value {
		result[31] = 1
	}
	return result
}

// DecodeBool decodes a boolean value from storage
func DecodeBool(data [32]byte) bool {
	return data[31] != 0
}

// EncodeAddress encodes an address (20 bytes) for storage
func EncodeAddress(address [20]byte) [32]byte {
	var result [32]byte
	copy(result[12:], address[:])
	return result
}

// DecodeAddress decodes an address from storage
func DecodeAddress(data [32]byte) [20]byte {
	var result [20]byte
	copy(result[:], data[12:32])
	return result
}