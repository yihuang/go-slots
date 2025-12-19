package slots

import (
	"math/big"
)

// DynamicArrayLayout handles storage layout for dynamic arrays
type DynamicArrayLayout struct {
	BaseSlot *big.Int // Slot where array length is stored
	ElementType Type
}

// NewDynamicArrayLayout creates a new dynamic array layout
func NewDynamicArrayLayout(baseSlot *big.Int, elementType Type) *DynamicArrayLayout {
	return &DynamicArrayLayout{
		BaseSlot:    baseSlot,
		ElementType: elementType,
	}
}

// GetElementSlot returns the storage slot for an array element at index
func (d *DynamicArrayLayout) GetElementSlot(index uint64) *big.Int {
	return ComputeDynamicArraySlot(d.BaseSlot, index)
}

// GetLengthSlot returns the slot containing the array length
func (d *DynamicArrayLayout) GetLengthSlot() *big.Int {
	return d.BaseSlot
}

// BytesLayout handles storage layout for bytes/string
type BytesLayout struct {
	BaseSlot *big.Int // Slot where length is stored (for dynamic) or data starts (for fixed)
	IsDynamic bool
	FixedSize uint64 // For bytesN, 0 for dynamic
}

// NewBytesLayout creates a new bytes layout
func NewBytesLayout(baseSlot *big.Int, isDynamic bool, fixedSize uint64) *BytesLayout {
	return &BytesLayout{
		BaseSlot:  baseSlot,
		IsDynamic: isDynamic,
		FixedSize: fixedSize,
	}
}

// GetDataSlot returns the starting slot for bytes data
func (b *BytesLayout) GetDataSlot() *big.Int {
	if !b.IsDynamic {
		// Fixed-size bytesN are stored directly in the slot
		return b.BaseSlot
	}

	// Dynamic bytes/string: data starts at keccak256(baseSlot)
	return ComputeBytesSlot(b.BaseSlot, true)
}

// GetLengthSlot returns the slot containing the length (for dynamic bytes/string)
func (b *BytesLayout) GetLengthSlot() *big.Int {
	return b.BaseSlot
}

// CalculateBytesSlots calculates how many slots are needed for bytes data
func CalculateBytesSlots(data []byte) uint64 {
	length := uint64(len(data))
	slots := length / 32
	if length%32 != 0 {
		slots++
	}
	return slots
}

// PackBytes packs bytes data into 32-byte chunks for storage
func PackBytes(data []byte) [][32]byte {
	var chunks [][32]byte
	for i := 0; i < len(data); i += 32 {
		var chunk [32]byte
		end := i + 32
		if end > len(data) {
			end = len(data)
		}
		// Copy data right-aligned into the chunk
		copy(chunk[32-(end-i):], data[i:end])
		chunks = append(chunks, chunk)
	}
	return chunks
}

// UnpackBytes unpacks bytes data from 32-byte chunks
func UnpackBytes(chunks [][32]byte) []byte {
	var data []byte
	for _, chunk := range chunks {
		// For each chunk, find where the actual data starts
		// (skip leading zeros since data is right-aligned)
		start := 0
		for start < 32 && chunk[start] == 0 {
			start++
		}
		data = append(data, chunk[start:]...)
	}
	return data
}

// EncodeDynamicArray encodes a dynamic array for storage
func EncodeDynamicArray(length uint64, elementType Type) ([32]byte, [][32]byte) {
	// First slot contains the length
	lengthSlot := EncodeUint(new(big.Int).SetUint64(length))

	// For now, return empty data slots
	// In a real implementation, you would encode each element
	return lengthSlot, nil
}

// DecodeDynamicArray decodes a dynamic array from storage
func DecodeDynamicArray(lengthSlot [32]byte, dataSlots [][32]byte, elementType Type) (uint64, [][32]byte) {
	length := DecodeUint(lengthSlot).Uint64()
	return length, dataSlots
}