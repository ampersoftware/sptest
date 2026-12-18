package sourcemod

import "testing"

func TestEntity_StartsUnspawnedWithNoProperties(t *testing.T) {
	loadServer(t, ``)

	ent := newEntity(7, "prop_dynamic", 0)

	if ent.index != 7 || ent.classname != "prop_dynamic" || ent.spawned || ent.removing || len(ent.props) != 0 {
		t.Errorf("newEntity() = %+v", ent)
	}
}
