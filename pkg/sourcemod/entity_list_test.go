package sourcemod

import (
	"slices"
	"testing"
)

func TestEntityList_CreatesAfterTheClientSlotsTakingTheLowestFreeIndex(t *testing.T) {
	loadServer(t, ``)
	list := newEntityList(4)

	first, second := list.create("a"), list.create("b")
	list.delete(first.index)
	third := list.create("c")

	if first.index != 5 || second.index != 6 || third.index != 5 {
		t.Errorf("indexes = %d, %d, %d; want 5, 6, 5", first.index, second.index, third.index)
	}
	if list.get(0) == nil || list.get(0).classname != "worldspawn" {
		t.Error("index 0 is not worldspawn")
	}
}

func TestEntityList_FindsByClassnameIgnoringCase(t *testing.T) {
	loadServer(t, ``)
	list := newEntityList(1)
	list.create("Prop_Dynamic")
	list.create("other")
	list.create("prop_dynamic")

	if got, want := list.byClassname("prop_dynamic"), []int{2, 4}; !slices.Equal(got, want) {
		t.Errorf("byClassname() = %v, want %v", got, want)
	}
	if got := list.next(2, "PROP_DYNAMIC"); got != 4 {
		t.Errorf("next(2) = %d, want 4", got)
	}
	if got := list.next(4, "prop_dynamic"); got != -1 {
		t.Errorf("next(4) = %d, want -1", got)
	}
}

func TestEntityList_KeepsMarkedEntitiesUntilDeleted(t *testing.T) {
	loadServer(t, ``)
	list := newEntityList(1)
	ent := list.create("a")

	list.markForRemoval(ent.index)
	list.markForRemoval(999)

	if got := list.pendingRemoval(); !slices.Equal(got, []int{ent.index}) {
		t.Errorf("pendingRemoval() = %v, want [%d]", got, ent.index)
	}
	if list.get(ent.index) == nil {
		t.Error("marked entity gone before delete")
	}
}

func TestEntityList_ReturnsNilWhenFull(t *testing.T) {
	loadServer(t, ``)
	list := newEntityList(MaxEntities - 2)

	if list.create("a") == nil {
		t.Fatal("create() = nil for the last free slot")
	}
	if got := list.create("b"); got != nil {
		t.Errorf("create() = %+v, want nil when full", got)
	}
}

func TestEntityList_ReferencesStopResolvingOnceTheIndexIsReused(t *testing.T) {
	loadServer(t, ``)
	l := newEntityList(1)
	first := l.create("prop_dynamic")
	ref := l.reference(first)

	if got := l.resolve(ref); got != first {
		t.Fatalf("resolve(ref) = %v, want the entity", got)
	}
	if got := l.resolve(int32(first.index)); got != first {
		t.Errorf("resolve(index) = %v, want the entity", got)
	}
	l.delete(first.index)
	second := l.create("prop_dynamic")

	if second.index != first.index || l.resolve(ref) != nil {
		t.Errorf("resolve(old ref) after reuse of index %d = %v, want nil", second.index, l.resolve(ref))
	}
	if got := l.resolve(l.reference(second)); got != second {
		t.Errorf("resolve(new ref) = %v, want the new entity", got)
	}
	if l.resolve(-1) != nil {
		t.Error("resolve(-1) = an entity, want nil")
	}
}
