package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

// ConVarQueryResult values.
const (
	conVarQueryOkay      int32 = 0
	conVarQueryNotFound  int32 = 1
	conVarQueryCancelled int32 = -1
)

func newConVarQuery(cookie int32, client int, name string, callback vm.FuncID, value int32) *conVarQuery {
	return &conVarQuery{cookie: cookie, client: client, name: name, callback: callback, value: value}
}

// conVarQuery is a QueryClientConVar waiting for the client's answer, which
// comes on the next frame.
type conVarQuery struct {
	cookie   int32
	client   int
	name     string
	callback vm.FuncID
	value    int32 // the plugin's value passed back to the callback
}

// answer runs the callback with the value the client holds, or NotFound.
func (q *conVarQuery) answer(s *server, cl *client) {
	result := conVarQueryNotFound
	value, ok := cl.conVars[q.name]
	if ok {
		result = conVarQueryOkay
	}
	s.call(q.callback, q.cookie, int32(q.client), result, q.name, value, q.value)
}

// cancel runs the callback as SourceMod does when the client disconnects
// before answering: Cancelled, with no name or value.
func (q *conVarQuery) cancel(s *server) {
	s.call(q.callback, q.cookie, int32(q.client), conVarQueryCancelled, "", "", q.value)
}
