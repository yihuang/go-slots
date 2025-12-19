package main

import (
	"fmt"
	"math/big"

	"github.com/yihuang/go-slots/pkg/slots"
)

func main() {
	fmt.Println("=== Solidity Storage Layout Example ===")

	// Example 1: Basic storage layout
	fmt.Println("\n1. Basic Storage Layout:")
	layout := slots.NewLayout()

	// Add some variables
	uint256 := slots.BasicType{Name: "uint256", SizeBits: 256, Signed: false}
	address := slots.BasicType{Name: "address", SizeBits: 160, Signed: false}

	layout.AddVariable("totalSupply", uint256)
	layout.AddVariable("owner", address)

	// Get slots
	if slot, ok := layout.GetSlot("totalSupply"); ok {
		fmt.Printf("  totalSupply: slot %v, type: %s\n", slot.Position, slot.Type.String())
	}

	if slot, ok := layout.GetSlot("owner"); ok {
		fmt.Printf("  owner: slot %v, type: %s\n", slot.Position, slot.Type.String())
	}

	fmt.Printf("  Total storage size: %d bytes\n", layout.StorageSize())

	// Example 2: Mapping
	fmt.Println("\n2. Mapping Example:")
	mappingSlot := big.NewInt(2)
	keyType := slots.BasicType{Name: "address", SizeBits: 160, Signed: false}
	valueType := slots.BasicType{Name: "uint256", SizeBits: 256, Signed: false}

	mappingStorage := slots.NewMappingStorage(mappingSlot, keyType, valueType)

	// Create a test address
	var testAddr [20]byte
	copy(testAddr[:], []byte("testaddr1234567890"))

	// Get slot for this address
	slot, err := mappingStorage.GetSlot(testAddr)
	if err != nil {
		fmt.Printf("  Error getting mapping slot: %v\n", err)
	} else {
		fmt.Printf("  Balance slot for address: %v\n", slot)
	}

	// Example 3: Dynamic array
	fmt.Println("\n3. Dynamic Array Example:")
	arraySlot := big.NewInt(3)
	elementType := slots.BasicType{Name: "uint256", SizeBits: 256, Signed: false}

	arrayLayout := slots.NewDynamicArrayLayout(arraySlot, elementType)

	fmt.Printf("  Array length slot: %v\n", arrayLayout.GetLengthSlot())
	fmt.Printf("  Array element 0 slot: %v\n", arrayLayout.GetElementSlot(0))
	fmt.Printf("  Array element 1 slot: %v\n", arrayLayout.GetElementSlot(1))

	// Example 4: Bytes storage
	fmt.Println("\n4. Bytes Storage Example:")
	bytesSlot := big.NewInt(4)
	bytesLayout := slots.NewBytesLayout(bytesSlot, true, 0) // dynamic bytes

	fmt.Printf("  Bytes length slot: %v\n", bytesLayout.GetLengthSlot())
	fmt.Printf("  Bytes data start slot: %v\n", bytesLayout.GetDataSlot())

	// Example 5: Encoding/decoding values
	fmt.Println("\n5. Value Encoding Example:")
	originalValue := big.NewInt(1234567890123456789)
	encoded := slots.EncodeUint(originalValue)
	decoded := slots.DecodeUint(encoded)

	fmt.Printf("  Original: %v\n", originalValue)
	fmt.Printf("  Encoded: %x...\n", encoded[:8])
	fmt.Printf("  Decoded: %v\n", decoded)

	// Verify
	if originalValue.Cmp(decoded) == 0 {
		fmt.Println("  ✓ Encoding/decoding successful")
	} else {
		fmt.Println("  ✗ Encoding/decoding failed")
	}

	fmt.Println("\n=== Example Complete ===")
}