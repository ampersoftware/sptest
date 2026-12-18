package sourcemod

import "errors"

var (
	// ErrPluginFailed is returned once the plugin has called SetFailState; its code no longer runs.
	ErrPluginFailed = errors.New("sourcemod: plugin is in a failed state")
	// ErrNoConVar is returned when a convar does not exist.
	ErrNoConVar = errors.New("sourcemod: no such convar")
	// ErrNoFreeEdict is returned when the entity table is full.
	ErrNoFreeEdict = errors.New("sourcemod: no free entity slots")
	// ErrNoFreeSlot is returned when every client slot is taken.
	ErrNoFreeSlot = errors.New("sourcemod: no free client slots")
	// ErrClientRejected is returned when the plugin's OnClientConnect refused a client.
	ErrClientRejected = errors.New("sourcemod: client rejected")
	// ErrNoClient is returned when no client is connected in a slot.
	ErrNoClient = errors.New("sourcemod: no client in slot")
	// ErrNoEntity is returned when an entity index is not a live entity.
	ErrNoEntity = errors.New("sourcemod: no such entity")
	// ErrUnknownGame is returned by Load when WithGame names a game the server cannot run.
	ErrUnknownGame = errors.New("sourcemod: unknown game")
	// ErrNoDetour is returned when the plugin has not created a detour of a function.
	ErrNoDetour = errors.New("sourcemod: no detour of function")
)
