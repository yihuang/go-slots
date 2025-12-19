package slots

import (
	"crypto/sha256"
	"math/big"
)

// MappingLayout handles storage layout for mappings
type MappingLayout struct {
	BaseSlot *big.Int // Slot where the mapping is defined
	KeyType  Type
	ValueType Type
}

// NewMappingLayout creates a new mapping layout
func NewMappingLayout(baseSlot *big.Int, keyType, valueType Type) *MappingLayout {
	return &MappingLayout{
		BaseSlot:  baseSlot,
		KeyType:   keyType,
		ValueType: valueType,
	}
}

// GetValueSlot returns the storage slot for a mapping key
func (m *MappingLayout) GetValueSlot(key interface{}) (*big.Int, error) {
	keyBytes, err := m.encodeKey(key)
	if err != nil {
		return nil, err
	}
	return ComputeMappingSlot(m.BaseSlot, keyBytes), nil
}

// encodeKey encodes a key according to its type for mapping slot computation
func (m *MappingLayout) encodeKey(key interface{}) ([]byte, error) {
	switch k := key.(type) {
	case *big.Int:
		return m.encodeUintKey(k), nil
	case uint64:
		return m.encodeUintKey(new(big.Int).SetUint64(k)), nil
	case [20]byte: // address
		return m.encodeAddressKey(k), nil
	case [32]byte: // bytes32
		return k[:], nil
	case []byte:
		return m.encodeBytesKey(k), nil
	case string:
		return m.encodeStringKey(k), nil
	case bool:
		return m.encodeBoolKey(k), nil
	default:
		// Try to handle as big.Int
		if bi, ok := key.(big.Int); ok {
			return m.encodeUintKey(&bi), nil
		}
		return nil, nil // Unsupported key type
	}
}

// encodeUintKey encodes an integer key (uint/int)
func (m *MappingLayout) encodeUintKey(value *big.Int) []byte {
	bytes := value.Bytes()
	if len(bytes) > 32 {
		bytes = bytes[:32]
	}
	result := make([]byte, 32)
	copy(result[32-len(bytes):], bytes)
	return result
}

// encodeAddressKey encodes an address key
func (m *MappingLayout) encodeAddressKey(address [20]byte) []byte {
	result := make([]byte, 32)
	copy(result[12:], address[:])
	return result
}

// encodeBytesKey encodes bytes key (padded to 32 bytes)
func (m *MappingLayout) encodeBytesKey(data []byte) []byte {
	result := make([]byte, 32)
	if len(data) > 32 {
		data = data[:32]
	}
	copy(result[32-len(data):], data)
	return result
}

// encodeStringKey encodes a string key (keccak256 hash)
func (m *MappingLayout) encodeStringKey(s string) []byte {
	hash := sha256.Sum256([]byte(s))
	return hash[:]
}

// encodeBoolKey encodes a boolean key
func (m *MappingLayout) encodeBoolKey(b bool) []byte {
	result := make([]byte, 32)
	if b {
		result[31] = 1
	}
	return result
}

// NestedMappingLayout handles nested mappings
type NestedMappingLayout struct {
	BaseSlot *big.Int
	KeyTypes []Type
	ValueType Type
}

// NewNestedMappingLayout creates a new nested mapping layout
func NewNestedMappingLayout(baseSlot *big.Int, keyTypes []Type, valueType Type) *NestedMappingLayout {
	return &NestedMappingLayout{
		BaseSlot:  baseSlot,
		KeyTypes:  keyTypes,
		ValueType: valueType,
	}
}

// GetValueSlot returns the storage slot for nested mapping keys
func (n *NestedMappingLayout) GetValueSlot(keys ...interface{}) (*big.Int, error) {
	if len(keys) != len(n.KeyTypes) {
		return nil, nil // Wrong number of keys
	}

	currentSlot := n.BaseSlot
	for i, key := range keys {
		keyBytes, err := encodeKeyForType(key, n.KeyTypes[i])
		if err != nil {
			return nil, err
		}
		currentSlot = ComputeMappingSlot(currentSlot, keyBytes)
	}

	return currentSlot, nil
}

// encodeKeyForType encodes a key according to a specific type
func encodeKeyForType(key interface{}, t Type) ([]byte, error) {
	// This is a simplified version - in reality, we need to handle ABI encoding
	switch t := t.(type) {
	case BasicType:
		switch key := key.(type) {
		case *big.Int:
			return encodeUintKey(key), nil
		case uint64:
			return encodeUintKey(new(big.Int).SetUint64(key)), nil
		case bool:
			return encodeBoolKey(key), nil
		case [20]byte:
			return encodeAddressKey(key), nil
		case [32]byte:
			return key[:], nil
		}
	case BytesType:
		if t.Fixed {
			// bytesN
			if data, ok := key.([]byte); ok {
				return encodeBytesKey(data), nil
			}
		} else {
			// bytes/string - use keccak256 hash
			if s, ok := key.(string); ok {
				hash := sha256.Sum256([]byte(s))
				return hash[:], nil
			}
		}
	}
	return nil, nil // Unsupported type
}

// Helper functions for key encoding
func encodeUintKey(value *big.Int) []byte {
	bytes := value.Bytes()
	if len(bytes) > 32 {
		bytes = bytes[:32]
	}
	result := make([]byte, 32)
	copy(result[32-len(bytes):], bytes)
	return result
}

func encodeAddressKey(address [20]byte) []byte {
	result := make([]byte, 32)
	copy(result[12:], address[:])
	return result
}

func encodeBytesKey(data []byte) []byte {
	result := make([]byte, 32)
	if len(data) > 32 {
		data = data[:32]
	}
	copy(result[32-len(data):], data)
	return result
}

func encodeBoolKey(b bool) []byte {
	result := make([]byte, 32)
	if b {
		result[31] = 1
	}
	return result
}

// MappingStorage provides a convenient interface for working with mappings
type MappingStorage struct {
	Layout *MappingLayout
}

// NewMappingStorage creates a new mapping storage interface
func NewMappingStorage(baseSlot *big.Int, keyType, valueType Type) *MappingStorage {
	return &MappingStorage{
		Layout: NewMappingLayout(baseSlot, keyType, valueType),
	}
}

// GetSlot returns the storage slot for a key
func (m *MappingStorage) GetSlot(key interface{}) (*big.Int, error) {
	return m.Layout.GetValueSlot(key)
}

// SetValue encodes a value for storage at the key's slot
func (m *MappingStorage) SetValue(key, value interface{}) (*big.Int, [32]byte, error) {
	slot, err := m.GetSlot(key)
	if err != nil {
		return nil, [32]byte{}, err
	}

	// Encode value based on type
	var encodedValue [32]byte
	switch v := value.(type) {
	case *big.Int:
		encodedValue = EncodeUint(v)
	case uint64:
		encodedValue = EncodeUint(new(big.Int).SetUint64(v))
	case bool:
		encodedValue = EncodeBool(v)
	case [20]byte:
		encodedValue = EncodeAddress(v)
	default:
		// Try to handle as bytes
		if bytes, ok := value.([]byte); ok {
			encodedValue = PackValue(bytes)
		}
	}

	return slot, encodedValue, nil
}