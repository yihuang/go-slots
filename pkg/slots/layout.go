package slots

import (
	"math/big"
)

// Layout represents the storage layout of a contract
type Layout struct {
	Slots map[string]Slot // Variable name -> slot
	Types map[string]Type // Type name -> type definition
}

// NewLayout creates a new empty layout
func NewLayout() *Layout {
	return &Layout{
		Slots: make(map[string]Slot),
		Types: make(map[string]Type),
	}
}

// AddVariable adds a variable to the layout
func (l *Layout) AddVariable(name string, t Type) error {
	// Calculate next available slot
	nextSlot := uint64(0)
	for _, slot := range l.Slots {
		slotPos := slot.Position.Uint64()
		// Calculate how many slots this variable occupies
		slotsOccupied := t.Size() / 32
		if t.Size()%32 != 0 {
			slotsOccupied++
		}
		endSlot := slotPos + slotsOccupied
		if endSlot > nextSlot {
			nextSlot = endSlot
		}
	}

	l.Slots[name] = ComputeSlot(nextSlot, t)
	return nil
}

// GetSlot returns the slot for a variable
func (l *Layout) GetSlot(name string) (Slot, bool) {
	slot, ok := l.Slots[name]
	return slot, ok
}

// ComputeStructLayout computes the storage layout for a struct
func ComputeStructLayout(s StructType) []Slot {
	var slots []Slot
	currentSlot := uint64(0)

	for _, field := range s.Fields {
		fieldSize := field.Type.Size()

		// Check if field crosses slot boundary
		slotsNeeded := fieldSize / 32
		if fieldSize%32 != 0 {
			slotsNeeded++
		}

		// Align to slot boundary if needed
		if field.Type.IsDynamic() {
			// Dynamic types start at a new slot
			slots = append(slots, Slot{
				Position: new(big.Int).SetUint64(currentSlot),
				Type:     field.Type,
			})
			currentSlot++
		} else {
			// Check if we need to start at a new slot
			remainingInCurrentSlot := 32 - (currentSlot*32 % 32)
			if remainingInCurrentSlot < 32 && fieldSize > remainingInCurrentSlot {
				// Move to next slot
				currentSlot++
			}

			slots = append(slots, Slot{
				Position: new(big.Int).SetUint64(currentSlot),
				Type:     field.Type,
			})
			currentSlot += slotsNeeded
		}
	}

	return slots
}

// StorageSize calculates the total storage size needed
func (l *Layout) StorageSize() uint64 {
	var maxSlot uint64
	for _, slot := range l.Slots {
		slotPos := slot.Position.Uint64()
		slotsOccupied := slot.Type.Size() / 32
		if slot.Type.Size()%32 != 0 {
			slotsOccupied++
		}
		endSlot := slotPos + slotsOccupied
		if endSlot > maxSlot {
			maxSlot = endSlot
		}
	}
	return maxSlot * 32 // Convert slots to bytes
}

// VariableInfo contains information about a variable's storage
type VariableInfo struct {
	Name     string
	Slot     Slot
	Offset   uint64 // Offset within slot (0-31)
	Size     uint64 // Size in bytes
	IsPacked bool   // Whether the variable is packed with others in the same slot
}

// GetVariableInfo returns detailed information about a variable's storage
func (l *Layout) GetVariableInfo(name string) (*VariableInfo, error) {
	slot, ok := l.Slots[name]
	if !ok {
		return nil, nil // Variable not found
	}

	// For now, assume each variable starts at a new slot
	// In a more complete implementation, we would track packing
	return &VariableInfo{
		Name:   name,
		Slot:   slot,
		Offset: 0,
		Size:   slot.Type.Size(),
		IsPacked: false,
	}, nil
}