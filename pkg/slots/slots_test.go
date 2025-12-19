package slots

import (
	"math/big"
	"testing"
)

func TestBasicTypes(t *testing.T) {
	// Test uint256
	uint256 := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	if uint256.Size() != 32 {
		t.Errorf("uint256.Size() = %d, want 32", uint256.Size())
	}
	if uint256.IsDynamic() {
		t.Error("uint256.IsDynamic() = true, want false")
	}

	// Test int128
	int128 := BasicType{Name: "int128", SizeBits: 128, Signed: true}
	if int128.Size() != 32 {
		t.Errorf("int128.Size() = %d, want 32", int128.Size())
	}

	// Test address
	address := BasicType{Name: "address", SizeBits: 160, Signed: false}
	if address.Size() != 32 {
		t.Errorf("address.Size() = %d, want 32", address.Size())
	}
}

func TestArrayTypes(t *testing.T) {
	// Test fixed-size array
	elementType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	arrayType := ArrayType{ElementType: elementType, Length: 10}
	if arrayType.Size() != 320 { // 10 * 32 bytes
		t.Errorf("arrayType.Size() = %d, want 320", arrayType.Size())
	}
	if arrayType.IsDynamic() {
		t.Error("arrayType.IsDynamic() = true, want false")
	}

	// Test dynamic array
	dynamicArray := DynamicArrayType{ElementType: elementType}
	if dynamicArray.Size() != 0 {
		t.Errorf("dynamicArray.Size() = %d, want 0", dynamicArray.Size())
	}
	if !dynamicArray.IsDynamic() {
		t.Error("dynamicArray.IsDynamic() = false, want true")
	}
}

func TestMappingType(t *testing.T) {
	keyType := BasicType{Name: "address", SizeBits: 160, Signed: false}
	valueType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	mappingType := MappingType{KeyType: keyType, ValueType: valueType}

	if mappingType.Size() != 0 {
		t.Errorf("mappingType.Size() = %d, want 0", mappingType.Size())
	}
	if mappingType.IsDynamic() {
		t.Error("mappingType.IsDynamic() = true, want false")
	}
}

func TestBytesType(t *testing.T) {
	// Test bytes32 (fixed)
	bytes32 := BytesType{Fixed: true, SizeBytes: 32}
	if bytes32.Size() != 32 {
		t.Errorf("bytes32.Size() = %d, want 32", bytes32.Size())
	}
	if bytes32.IsDynamic() {
		t.Error("bytes32.IsDynamic() = true, want false")
	}

	// Test dynamic bytes
	dynamicBytes := BytesType{Fixed: false, SizeBytes: 0}
	if dynamicBytes.Size() != 0 {
		t.Errorf("dynamicBytes.Size() = %d, want 0", dynamicBytes.Size())
	}
	if !dynamicBytes.IsDynamic() {
		t.Error("dynamicBytes.IsDynamic() = false, want true")
	}
}

func TestComputeSlot(t *testing.T) {
	tType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	slot := ComputeSlot(5, tType)

	if slot.Position.Uint64() != 5 {
		t.Errorf("slot.Position = %d, want 5", slot.Position.Uint64())
	}
	if slot.Type.String() != "uint256" {
		t.Errorf("slot.Type.String() = %s, want uint256", slot.Type.String())
	}
}

func TestComputeArraySlot(t *testing.T) {
	elementType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	arraySlot := big.NewInt(10)

	// Test fixed array element
	slot1 := ComputeArraySlot(arraySlot, 0, elementType)
	if slot1.Uint64() != 10 {
		t.Errorf("slot1 = %d, want 10", slot1.Uint64())
	}

	slot2 := ComputeArraySlot(arraySlot, 1, elementType)
	if slot2.Uint64() != 11 {
		t.Errorf("slot2 = %d, want 11", slot2.Uint64())
	}

	// Test fixed array with dynamic element
	// In a fixed array, dynamic elements are stored as pointers
	dynamicElement := BytesType{Fixed: false, SizeBytes: 0}
	slot3 := ComputeArraySlot(arraySlot, 0, dynamicElement)
	// Dynamic elements in fixed arrays still occupy a slot
	if slot3.Uint64() != 10 {
		t.Errorf("slot3 = %d, want 10", slot3.Uint64())
	}
}

func TestPackUnpackValue(t *testing.T) {
	// Test packing and unpacking
	value := []byte{0x01, 0x02, 0x03}
	packed := PackValue(value)

	// Verify packed is 32 bytes
	if len(packed) != 32 {
		t.Errorf("packed length = %d, want 32", len(packed))
	}

	// Verify last 3 bytes match
	if packed[29] != 0x01 || packed[30] != 0x02 || packed[31] != 0x03 {
		t.Error("packed value doesn't match original")
	}

	unpacked := UnpackValue(packed)
	if len(unpacked) != 3 {
		t.Errorf("unpacked length = %d, want 3", len(unpacked))
	}
	if unpacked[0] != 0x01 || unpacked[1] != 0x02 || unpacked[2] != 0x03 {
		t.Error("unpacked value doesn't match original")
	}
}

func TestEncodeDecodeUint(t *testing.T) {
	value := big.NewInt(123456789)
	encoded := EncodeUint(value)
	decoded := DecodeUint(encoded)

	if value.Cmp(decoded) != 0 {
		t.Errorf("decoded = %v, want %v", decoded, value)
	}
}

func TestEncodeDecodeBool(t *testing.T) {
	// Test true
	encodedTrue := EncodeBool(true)
	decodedTrue := DecodeBool(encodedTrue)
	if !decodedTrue {
		t.Error("DecodeBool(true) = false, want true")
	}

	// Test false
	encodedFalse := EncodeBool(false)
	decodedFalse := DecodeBool(encodedFalse)
	if decodedFalse {
		t.Error("DecodeBool(false) = true, want false")
	}
}

func TestEncodeDecodeAddress(t *testing.T) {
	var addr [20]byte
	copy(addr[:], []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20})

	encoded := EncodeAddress(addr)
	decoded := DecodeAddress(encoded)

	if decoded != addr {
		t.Error("Decoded address doesn't match original")
	}
}

func TestLayout(t *testing.T) {
	layout := NewLayout()

	// Add some variables
	uint256 := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	address := BasicType{Name: "address", SizeBits: 160, Signed: false}

	err := layout.AddVariable("myUint", uint256)
	if err != nil {
		t.Errorf("AddVariable failed: %v", err)
	}

	err = layout.AddVariable("myAddress", address)
	if err != nil {
		t.Errorf("AddVariable failed: %v", err)
	}

	// Check slots
	slot1, ok := layout.GetSlot("myUint")
	if !ok {
		t.Error("GetSlot(myUint) not found")
	}
	if slot1.Position.Uint64() != 0 {
		t.Errorf("myUint slot = %d, want 0", slot1.Position.Uint64())
	}

	slot2, ok := layout.GetSlot("myAddress")
	if !ok {
		t.Error("GetSlot(myAddress) not found")
	}
	if slot2.Position.Uint64() != 1 {
		t.Errorf("myAddress slot = %d, want 1", slot2.Position.Uint64())
	}

	// Check storage size
	size := layout.StorageSize()
	if size != 64 { // 2 slots * 32 bytes
		t.Errorf("StorageSize = %d, want 64", size)
	}
}