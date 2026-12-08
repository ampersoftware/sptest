package sourcemod

// classnameProp is the datamap property holding an entity's classname, which
// GetEntityClassname reads.
const classnameProp = "m_iClassname"

func newEntity(index int, classname string) *entity {
	return &entity{index: index, classname: classname, props: map[string]any{}}
}

// entity is one edict.
type entity struct {
	index     int
	classname string
	props     map[string]any // int32, float32, string or [3]float32, by property name
	inputs    []entityInput  // inputs the plugin sent, in order
	hooks     []entityHook   // SDKHooks on this entity
	spawned   bool
	removing  bool // marked for deletion at the end of the frame
}
