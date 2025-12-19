package slots

import (
	"math/big"
	"testing"
)

func TestMappingLayout(t *testing.T) {
	keyType := BasicType{Name: "address", SizeBits: 160, Signed: false}
	valueType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	baseSlot := big.NewInt(3)

	layout := NewMappingLayout(baseSlot, keyType, valueType)

	// Test with address key
	var addr [20]byte
	copy(addr[:], []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20})

	slot, err := layout.GetValueSlot(addr)
	if err != nil {
		t.Errorf("GetValueSlot failed: %v", err)
	}

	if slot == nil {
		t.Error("GetValueSlot returned nil slot")
	}

	// Slot should be different from base slot (hashed)
	if slot.Cmp(baseSlot) == 0 {
		t.Error("Mapping slot should not equal base slot")
	}
}

func TestMappingStorage(t *testing.T) {
	keyType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	valueType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	baseSlot := big.NewInt(5)

	storage := NewMappingStorage(baseSlot, keyType, valueType)

	// Test getting slot for a key
	key := big.NewInt(123)
	slot, err := storage.GetSlot(key)
	if err != nil {
		t.Errorf("GetSlot failed: %v", err)
	}

	if slot == nil {
		t.Error("GetSlot returned nil")
	}

	// Test setting a value
	value := big.NewInt(456)
	valueSlot, encodedValue, err := storage.SetValue(key, value)
	if err != nil {
		t.Errorf("SetValue failed: %v", err)
	}

	// Slot should match
	if valueSlot.Cmp(slot) != 0 {
		t.Error("SetValue returned different slot than GetSlot")
	}

	// Verify encoded value
	decodedValue := DecodeUint(encodedValue)
	if decodedValue.Cmp(value) != 0 {
		t.Errorf("Decoded value = %v, want %v", decodedValue, value)
	}
}

func TestEncodeKeyTypes(t *testing.T) {
	// Test uint key encoding
	uintKey := big.NewInt(0x1234567890ABCDEF)
	encodedUint := encodeUintKey(uintKey)
	if len(encodedUint) != 32 {
		t.Errorf("encodeUintKey length = %d, want 32", len(encodedUint))
	}

	// Test address key encoding
	var addr [20]byte
	copy(addr[:], []byte("testaddr1234567890"))
	encodedAddr := encodeAddressKey(addr)
	if len(encodedAddr) != 32 {
		t.Errorf("encodeAddressKey length = %d, want 32", len(encodedAddr))
	}
	// Address should be in last 20 bytes
	for i := 0; i < 12; i++ {
		if encodedAddr[i] != 0 {
			t.Errorf("encodeAddressKey byte[%d] = %d, want 0", i, encodedAddr[i])
		}
	}

	// Test bool key encoding
	encodedTrue := encodeBoolKey(true)
	if encodedTrue[31] != 1 {
		t.Error("encodeBoolKey(true) last byte should be 1")
	}

	encodedFalse := encodeBoolKey(false)
	if encodedFalse[31] != 0 {
		t.Error("encodeBoolKey(false) last byte should be 0")
	}

	// Test bytes key encoding
	bytesKey := []byte{1, 2, 3, 4, 5}
	encodedBytes := encodeBytesKey(bytesKey)
	if len(encodedBytes) != 32 {
		t.Errorf("encodeBytesKey length = %d, want 32", len(encodedBytes))
	}
	// Should be right-aligned
	if encodedBytes[27] != 1 || encodedBytes[28] != 2 || encodedBytes[29] != 3 ||
		encodedBytes[30] != 4 || encodedBytes[31] != 5 {
		t.Error("encodeBytesKey not right-aligned correctly")
	}
}

func TestNestedMappingLayout(t *testing.T) {
	keyType1 := BasicType{Name: "address", SizeBits: 160, Signed: false}
	keyType2 := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	valueType := BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	baseSlot := big.NewInt(7)

	layout := NewNestedMappingLayout(baseSlot, []Type{keyType1, keyType2}, valueType)

	// Test with address and uint keys
	var addr [20]byte
	copy(addr[:], []byte("nestedtestaddr12345"))
	uintKey := big.NewInt(999)

	slot, err := layout.GetValueSlot(addr, uintKey)
	if err != nil {
		t.Errorf("GetValueSlot failed: %v", err)
	}

	if slot == nil {
		t.Error("GetValueSlot returned nil")
	}

	// Slot should be different from base slot (double hashed)
	if slot.Cmp(baseSlot) == 0 {
		t.Error("Nested mapping slot should not equal base slot")
	}
}

func TestComputeMappingSlot(t *testing.T) {
	mappingSlot := big.NewInt(10)
	key := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}

	result := ComputeMappingSlot(mappingSlot, key)

	if result == nil {
		t.Error("ComputeMappingSlot returned nil")
	}

	// Result should be different from mapping slot
	if result.Cmp(mappingSlot) == 0 {
		t.Error("ComputeMappingSlot result should not equal mapping slot")
	}

	// Test with shorter key
	shortKey := []byte{1, 2, 3}
	result2 := ComputeMappingSlot(mappingSlot, shortKey)
	if result2 == nil {
		t.Error("ComputeMappingSlot with short key returned nil")
	}

	// Different keys should produce different slots
	if result.Cmp(result2) == 0 {
		t.Error("Different keys should produce different slots")
	}
}

func TestMappingWithDifferentKeyTypes(t *testing.T) {
	baseSlot := big.NewInt(15)

	tests := []struct {
		name     string
		keyType  Type
		key      interface{}
		valueType Type
	}{
		{
			name:     "uint256 key",
			keyType:  BasicType{Name: "uint256", SizeBits: 256, Signed: false},
			key:      big.NewInt(12345),
			valueType: BasicType{Name: "uint256", SizeBits: 256, Signed: false},
		},
		{
			name:     "address key",
			keyType:  BasicType{Name: "address", SizeBits: 160, Signed: false},
			key:      [20]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
			valueType: BasicType{Name: "bool", SizeBits: 8, Signed: false},
		},
		{
			name:     "bool key",
			keyType:  BasicType{Name: "bool", SizeBits: 8, Signed: false},
			key:      true,
			valueType: BasicType{Name: "address", SizeBits: 160, Signed: false},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			layout := NewMappingLayout(baseSlot, test.keyType, test.valueType)
			slot, err := layout.GetValueSlot(test.key)
			if err != nil {
				t.Errorf("GetValueSlot failed: %v", err)
			}
			if slot == nil {
				t.Error("GetValueSlot returned nil")
			}
		})
	}
}