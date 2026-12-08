package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newClientNatives(s *server) *clientNatives {
	return &clientNatives{s: s}
}

// clientNatives implements client queries. No clients are connected yet:
// every slot is empty, and natives that need a connected client raise the
// error SourceMod raises for an empty slot.
type clientNatives struct {
	s *server
}

func (n *clientNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"IsClientConnected": n.isClientConnected,
		"IsClientInGame":    n.isClientConnected,
		"IsFakeClient":      n.requireConnected,
		"IsClientSourceTV":  n.requireConnected,
		"IsClientReplay":    n.requireConnected,
		"GetClientTeam":     n.requireConnected,
		"GetClientOfUserId": n.getClientOfUserID,
	}
}

// checkIndex raises SourceMod's error for an index outside 1..MaxClients.
func (n *clientNatives) checkIndex(c vm.Call) int {
	client := c.Int(1)
	if client < 1 || client > n.s.maxClients {
		c.Throw("client index %d is invalid", client)
	}
	return client
}

// IsClientConnected(int client), IsClientInGame(int client)
func (n *clientNatives) isClientConnected(c vm.Call) int32 {
	n.checkIndex(c)
	return 0
}

// requireConnected implements natives that only work on a connected client.
func (n *clientNatives) requireConnected(c vm.Call) int32 {
	c.Throw("client %d is not connected", n.checkIndex(c))
	return 0
}

// GetClientOfUserId(int userid)
func (n *clientNatives) getClientOfUserID(c vm.Call) int32 {
	return 0
}
