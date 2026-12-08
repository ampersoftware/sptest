package sourcemod

func newEvent(name string, fields map[string]any) *event {
	copied := make(map[string]any, len(fields))
	for key, value := range fields {
		copied[key] = value
	}
	return &event{name: name, fields: copied}
}

// event is a game event being fired.
type event struct {
	name          string
	fields        map[string]any // int, int32, float32, float64, bool or string
	dontBroadcast bool
}
