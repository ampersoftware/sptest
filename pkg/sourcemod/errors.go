package sourcemod

import "errors"

var (
	// ErrPluginFailed is returned once the plugin has called SetFailState; its code no longer runs.
	ErrPluginFailed = errors.New("sourcemod: plugin is in a failed state")
	// ErrNoConVar is returned when a convar does not exist.
	ErrNoConVar = errors.New("sourcemod: no such convar")
	// ErrNoFreeEdict is returned when the entity table is full.
	ErrNoFreeEdict = errors.New("sourcemod: no free entity slots")
)
