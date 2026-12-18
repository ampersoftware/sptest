package sourcemod

import (
	"fmt"
	"strings"
)

const (
	// entityRefFlag marks an entity reference rather than an index.
	entityRefFlag int32 = -1 << 31
	// entityIndexBits is the width of the index in an entity reference
	// (NUM_ENT_ENTRY_BITS); the serial sits above it.
	entityIndexBits = 12
	// entitySerialMask keeps the serial of an entity reference.
	entitySerialMask int32 = 0x7fff
)

func newEntityList(maxClients int) *entityList {
	return &entityList{firstFree: maxClients + 1, entities: map[int]*entity{0: newEntity(0, "worldspawn", 0)},
		serials: map[int]int32{}}
}

// entityList is the edict table. Index 0 is the world and 1..MaxClients belong
// to clients, so other entities start after them, taking the lowest free index
// like the engine. Each index counts the entities created at it, so a
// reference to an entity that was deleted does not name the next one.
type entityList struct {
	firstFree int
	entities  map[int]*entity
	serials   map[int]int32 // the serial of the next entity at each index
}

// add places a new entity of classname at index with the index's next serial.
func (l *entityList) add(index int, classname string) *entity {
	ent := newEntity(index, classname, l.serials[index])
	l.serials[index] = (l.serials[index] + 1) & entitySerialMask
	l.entities[index] = ent
	return ent
}

// reference returns the reference to ent, as EntIndexToEntRef makes it.
func (l *entityList) reference(ent *entity) int32 {
	return entityRefFlag | ent.serial<<entityIndexBits | int32(ent.index)
}

// resolve returns the live entity an index or a reference names, or nil for
// a reference to an entity that is gone.
func (l *entityList) resolve(ref int32) *entity {
	if ref&entityRefFlag == 0 {
		return l.entities[int(ref)]
	}
	ent := l.entities[int(ref&(1<<entityIndexBits-1))]
	if ent == nil || ent.serial != ref>>entityIndexBits&entitySerialMask {
		return nil
	}
	return ent
}

// create adds an entity of classname, or returns nil when the table is full.
func (l *entityList) create(classname string) *entity {
	for index := l.firstFree; index < MaxEntities; index++ {
		if _, taken := l.entities[index]; !taken {
			return l.add(index, classname)
		}
	}
	return nil
}

// createAt adds an entity of classname at index, which must be free: the
// engine places a client's player entity in the client's slot.
func (l *entityList) createAt(index int, classname string) *entity {
	if _, taken := l.entities[index]; taken {
		panic(fmt.Sprintf("sourcemod: entity %d already exists", index))
	}
	return l.add(index, classname)
}

// get returns the live entity at index, or nil.
func (l *entityList) get(index int) *entity {
	return l.entities[index]
}

// markForRemoval schedules an entity's deletion at the end of the frame.
func (l *entityList) markForRemoval(index int) {
	if ent := l.entities[index]; ent != nil {
		ent.removing = true
	}
}

// pendingRemoval returns the indexes of entities marked for removal.
func (l *entityList) pendingRemoval() []int {
	var indexes []int
	for index := range MaxEntities {
		if ent := l.entities[index]; ent != nil && ent.removing {
			indexes = append(indexes, index)
		}
	}
	return indexes
}

// delete removes the entity at index immediately.
func (l *entityList) delete(index int) {
	delete(l.entities, index)
}

// byClassname returns the indexes of live entities of classname (ignoring case), in order.
func (l *entityList) byClassname(classname string) []int {
	var indexes []int
	for index := range MaxEntities {
		if ent := l.entities[index]; ent != nil && strings.EqualFold(ent.classname, classname) {
			indexes = append(indexes, index)
		}
	}
	return indexes
}

// next returns the first live entity of classname after index start, or -1.
func (l *entityList) next(start int, classname string) int {
	for index := max(start+1, 0); index < MaxEntities; index++ {
		if ent := l.entities[index]; ent != nil && strings.EqualFold(ent.classname, classname) {
			return index
		}
	}
	return -1
}
