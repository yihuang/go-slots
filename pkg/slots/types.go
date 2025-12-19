package slots

import (
)

// Type represents a Solidity type
type Type interface {
	// Size returns the size in bytes that this type occupies in storage
	Size() uint64
	// IsDynamic returns true if the type is dynamically sized
	IsDynamic() bool
	// String returns the type representation
	String() string
}

// BasicType represents a basic Solidity type (uint, int, bool, address, bytesN, etc.)
type BasicType struct {
	Name     string
	SizeBits uint64 // Size in bits (e.g., 256 for uint256)
	Signed   bool   // true for int types, false for uint types
}

func (t BasicType) Size() uint64 {
	// All basic types occupy 32 bytes (256 bits) in storage
	return 32
}

func (t BasicType) IsDynamic() bool {
	return false
}

func (t BasicType) String() string {
	return t.Name
}

// ArrayType represents a fixed-size array
type ArrayType struct {
	ElementType Type
	Length      uint64
}

func (t ArrayType) Size() uint64 {
	// Fixed-size arrays occupy elementSize * length bytes
	return t.ElementType.Size() * t.Length
}

func (t ArrayType) IsDynamic() bool {
	return t.ElementType.IsDynamic()
}

func (t ArrayType) String() string {
	return "[" + string(rune(t.Length)) + "]"
}

// DynamicArrayType represents a dynamically-sized array
type DynamicArrayType struct {
	ElementType Type
}

func (t DynamicArrayType) Size() uint64 {
	// Dynamic arrays don't have a fixed size in storage
	return 0
}

func (t DynamicArrayType) IsDynamic() bool {
	return true
}

func (t DynamicArrayType) String() string {
	return "[]"
}

// MappingType represents a mapping
type MappingType struct {
	KeyType   Type
	ValueType Type
}

func (t MappingType) Size() uint64 {
	// Mappings don't occupy storage slots directly
	return 0
}

func (t MappingType) IsDynamic() bool {
	return false // Mappings are not dynamic in the sense of storage layout
}

func (t MappingType) String() string {
	return "mapping"
}

// StructType represents a struct
type StructType struct {
	Name   string
	Fields []StructField
}

type StructField struct {
	Name string
	Type Type
}

func (t StructType) Size() uint64 {
	var total uint64
	for _, field := range t.Fields {
		total += field.Type.Size()
	}
	return total
}

func (t StructType) IsDynamic() bool {
	for _, field := range t.Fields {
		if field.Type.IsDynamic() {
			return true
		}
	}
	return false
}

func (t StructType) String() string {
	return t.Name
}

// BytesType represents bytes or string
type BytesType struct {
	Fixed bool   // true for bytesN, false for bytes/string
	SizeBytes  uint64 // size in bytes for bytesN, 0 for dynamic bytes/string
}

func (t BytesType) Size() uint64 {
	if t.Fixed {
		// bytesN occupies exactly N bytes, padded to 32 bytes
		return 32
	}
	// Dynamic bytes/string doesn't have fixed size
	return 0
}

func (t BytesType) IsDynamic() bool {
	return !t.Fixed
}

func (t BytesType) String() string {
	if t.Fixed {
		return "bytes"
	}
	return "bytes"
}