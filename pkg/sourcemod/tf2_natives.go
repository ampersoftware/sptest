package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newTF2Natives(s *server) *tf2Natives {
	return &tf2Natives{s: s}
}

// tf2Natives implements the natives of the TF2 extension that ships with
// SourceMod (tf2.inc). Every call that changes the game is recorded.
// Third-party TF2 extensions (TF2 Attributes, TF Econ Data, TF2Items) are not
// modelled; tests stand in for them with MockNative and StubNative.
type tf2Natives struct {
	s *server
}

func (n *tf2Natives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"TF2_RespawnPlayer":  n.respawnPlayer,
		"TF2_RemoveWearable": n.removeWearable,
	}
}

// player returns the in-game client argument 1 names.
func (n *tf2Natives) player(c vm.Call) *client {
	index := c.Int(1)
	if index < 1 || index > n.s.maxClients {
		c.Throw("client index %d is invalid", index)
	}
	cl := n.s.clients[index]
	if cl == nil || !cl.inGame {
		c.Throw("client %d is not in game", index)
	}
	return cl
}

// TF2_RespawnPlayer(int client) brings the player back alive.
func (n *tf2Natives) respawnPlayer(c vm.Call) int32 {
	cl := n.player(c)
	n.s.entities.get(cl.index).props[lifeStateProp] = lifeAlive
	n.s.record("TF2_RespawnPlayer", cl.index)
	return 0
}

// TF2_RemoveWearable(int client, int wearable) removes the wearable entity.
func (n *tf2Natives) removeWearable(c vm.Call) int32 {
	cl := n.player(c)
	wearable := n.s.entities.resolve(c.Arg(2))
	if wearable == nil {
		c.Throw("entity %d is invalid", c.Int(2))
	}
	n.s.entities.markForRemoval(wearable.index)
	n.s.record("TF2_RemoveWearable", cl.index, wearable.index)
	return 0
}
