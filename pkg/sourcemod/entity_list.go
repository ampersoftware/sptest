package sourcemod

import (
	"fmt"
	"strings"
)

func newEntityList(maxClients int) *entityList {
	return &entityList{firstFree: maxClients + 1, entities: map[int]*entity{0: newEntity(0, "worldspawn")}}
}

// entityList is the edict table. Index 0 is the world and 1..MaxClients belong
// to clients, so other entities start after them, taking the lowest free index
// like the engine.
type entityList struct {
	firstFree int
	entities  map[int]*entity
}

// create adds an entity of classname, or returns nil when the table is full.
func (l *entityList) create(classname string) *entity {
	for index := l.firstFree; index < MaxEntities; index++ {
		if _, taken := l.entities[index]; !taken {
			ent := newEntity(index, classname)
			l.entities[index] = ent
			return ent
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
	ent := newEntity(index, classname)
	l.entities[index] = ent
	return ent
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
