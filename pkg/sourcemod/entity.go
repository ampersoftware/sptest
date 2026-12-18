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

	// flagsProp holds an entity's FL_ flags, which GetEntityFlags reads.
	flagsProp = "m_fFlags"

	// edictChanged is FL_EDICT_CHANGED: the edict's state changed this frame.
	edictChanged int32 = 1 << 0
)

func newEntity(index int, classname string, serial int32) *entity {
	return &entity{index: index, classname: classname, serial: serial, props: map[string]any{}}
}

// entity is one edict.
type entity struct {
	index      int
	serial     int32 // counts the entities created at index before this one
	classname  string
	props      map[string]any // int32, float32, string or [3]float32, by property name
	inputs     []EntityInput  // inputs the plugin sent, in order
	hooks      []entityHook   // SDKHooks on this entity
	netClass   string         // the server class GetEntityNetClass gives, as SetEntityNetClass set it
	edictFlags int32          // m_fStateFlags, which GetEdictFlags reads
	spawned    bool
	removing   bool // marked for deletion at the end of the frame
}
