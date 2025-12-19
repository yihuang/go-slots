package slots

import (
	"math/big"
	"testing"
)

func TestDynamicArrayLayout(t *testing.T) {
	elementType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	baseSlot := big.NewInt(5)

	layout := NewDynamicArrayLayout(baseSlot, elementType)

	// Check length slot
	lengthSlot := layout.GetLengthSlot()
	if lengthSlot.Cmp(baseSlot) != 0 {
		t.Errorf("GetLengthSlot() = %v, want %v", lengthSlot, baseSlot)
	}

	// Check element slots (they should be hashed positions)
	elementSlot0 := layout.GetElementSlot(0)
	elementSlot1 := layout.GetElementSlot(1)

	// Verify they're different
	if elementSlot0.Cmp(elementSlot1) == 0 {
		t.Error("Element slots 0 and 1 should be different")
	}

	// Verify they're not the same as base slot
	// Note: For dynamic arrays with static elements, the first element might be at baseSlot + 1
	// since slot 0 stores the length. But our implementation hashes it.
	if elementSlot0.Cmp(baseSlot) == 0 {
		t.Error("Element slot 0 should not equal base slot (should be hashed)")
	}
}

func TestBytesLayout(t *testing.T) {
	// Test fixed bytes
	baseSlot := big.NewInt(10)
	fixedBytesLayout := NewBytesLayout(baseSlot, false, 32)

	dataSlot := fixedBytesLayout.GetDataSlot()
	if dataSlot.Cmp(baseSlot) != 0 {
		t.Errorf("GetDataSlot() for fixed bytes = %v, want %v", dataSlot, baseSlot)
	}

	lengthSlot := fixedBytesLayout.GetLengthSlot()
	if lengthSlot.Cmp(baseSlot) != 0 {
		t.Errorf("GetLengthSlot() for fixed bytes = %v, want %v", lengthSlot, baseSlot)
	}

	// Test dynamic bytes
	dynamicBytesLayout := NewBytesLayout(baseSlot, true, 0)
	dynamicDataSlot := dynamicBytesLayout.GetDataSlot()

	// Dynamic data slot should be hashed
	if dynamicDataSlot.Cmp(baseSlot) == 0 {
		t.Error("GetDataSlot() for dynamic bytes should not equal base slot")
	}
}

func TestCalculateBytesSlots(t *testing.T) {
	tests := []struct {
		data     []byte
		expected uint64
	}{
		{[]byte{}, 0},                    // 0 bytes
		{make([]byte, 32), 1},            // exactly 32 bytes
		{make([]byte, 33), 2},            // 33 bytes needs 2 slots
		{make([]byte, 64), 2},            // exactly 64 bytes
		{make([]byte, 65), 3},            // 65 bytes needs 3 slots
	}

	for _, test := range tests {
		result := CalculateBytesSlots(test.data)
		if result != test.expected {
			t.Errorf("CalculateBytesSlots(%d bytes) = %d, want %d",
				len(test.data), result, test.expected)
		}
	}
}

func TestPackUnpackBytes(t *testing.T) {
	// Test with data that fits in one chunk
	data1 := []byte{1, 2, 3, 4, 5}
	chunks1 := PackBytes(data1)
	unpacked1 := UnpackBytes(chunks1)

	if len(unpacked1) != len(data1) {
		t.Errorf("Unpacked length = %d, want %d", len(unpacked1), len(data1))
	}
	for i := range data1 {
		if unpacked1[i] != data1[i] {
			t.Errorf("Unpacked[%d] = %d, want %d", i, unpacked1[i], data1[i])
		}
	}

	// Test with data that spans multiple chunks (no zero values)
	data2 := make([]byte, 40)
	for i := range data2 {
		data2[i] = byte(i + 1) // Start from 1 to avoid zero values
	}
	chunks2 := PackBytes(data2)
	if len(chunks2) != 2 {
		t.Errorf("PackBytes(40 bytes) produced %d chunks, want 2", len(chunks2))
	}

	unpacked2 := UnpackBytes(chunks2)
	if len(unpacked2) != len(data2) {
		t.Errorf("Unpacked length = %d, want %d", len(unpacked2), len(data2))
	}
	for i := range data2 {
		if unpacked2[i] != data2[i] {
			t.Errorf("Unpacked[%d] = %d, want %d", i, unpacked2[i], data2[i])
		}
	}
}

func TestEncodeDecodeDynamicArray(t *testing.T) {
	elementType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	length := uint64(5)

	lengthSlot, dataSlots := EncodeDynamicArray(length, elementType)

	// Verify length slot
	decodedLength, decodedDataSlots := DecodeDynamicArray(lengthSlot, dataSlots, elementType)
	if decodedLength != length {
		t.Errorf("Decoded length = %d, want %d", decodedLength, length)
	}

	// Data slots should be nil for this simple implementation
	if decodedDataSlots != nil {
		t.Error("Decoded data slots should be nil for empty array")
	}
}

func TestStructLayout(t *testing.T) {
	// Create a simple struct with uint256 and address
	structType := StructType{
		Name: "MyStruct",
		Fields: []StructField{
			{Name: "value", Type: BasicType{Name: "uint256", SizeBits: 256, Signed: false}},
			{Name: "owner", Type: BasicType{Name: "address", SizeBits: 160, Signed: false}},
		},
	}

	slots := ComputeStructLayout(structType)

	// Should have 2 slots (uint256 and address each take full slot)
	if len(slots) != 2 {
		t.Errorf("ComputeStructLayout returned %d slots, want 2", len(slots))
	}

	// Check slot positions
	if slots[0].Position.Uint64() != 0 {
		t.Errorf("First slot position = %d, want 0", slots[0].Position.Uint64())
	}
	if slots[1].Position.Uint64() != 1 {
		t.Errorf("Second slot position = %d, want 1", slots[1].Position.Uint64())
	}

	// Check types
	if slots[0].Type.String() != "uint256" {
		t.Errorf("First slot type = %s, want uint256", slots[0].Type.String())
	}
	if slots[1].Type.String() != "address" {
		t.Errorf("Second slot type = %s, want address", slots[1].Type.String())
	}
}

func TestStructWithDynamicField(t *testing.T) {
	// Struct with static and dynamic fields
	structType := StructType{
		Name: "MixedStruct",
		Fields: []StructField{
			{Name: "id", Type: BasicType{Name: "uint256", SizeBits: 256, Signed: false}},
			{Name: "data", Type: BytesType{Fixed: false, SizeBytes: 0}}, // dynamic bytes
		},
	}

	slots := ComputeStructLayout(structType)

	// Should have 2 slots (uint256 + dynamic bytes pointer)
	if len(slots) != 2 {
		t.Errorf("ComputeStructLayout returned %d slots, want 2", len(slots))
	}

	// Dynamic field should be marked as dynamic
	if !slots[1].Type.IsDynamic() {
		t.Error("Second slot (dynamic bytes) should be marked as dynamic")
	}
}