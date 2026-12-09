package sourcemod

const (
	// classnameProp is the datamap property holding an entity's classname,
	// which GetEntityClassname reads.
	classnameProp = "m_iClassname"
	// teamProp holds an entity's team, which GetClientTeam reads for a player.
	teamProp = "m_iTeamNum"
	// lifeStateProp holds a player's life state, which IsPlayerAlive reads.
	lifeStateProp = "m_lifeState"
	// itemDefinitionProp holds the item definition index of an econ item.
	itemDefinitionProp = "m_iItemDefinitionIndex"
)

func newEntity(index int, classname string) *entity {
	return &entity{index: index, classname: classname, props: map[string]any{}}
}

// entity is one edict.
type entity struct {
	index     int
	classname string
	props     map[string]any // int32, float32, string or [3]float32, by property name
	inputs    []EntityInput  // inputs the plugin sent, in order
	hooks     []entityHook   // SDKHooks on this entity
	spawned   bool
	removing  bool // marked for deletion at the end of the frame
}
