package sourcemod

func newEntityInput(name, value string) EntityInput {
	return EntityInput{Name: name, Value: value}
}

// EntityInput is an input the plugin sent an entity with AcceptEntityInput.
type EntityInput struct {
	Name  string
	Value string // value of the SetVariant* call before it, or ""
}
