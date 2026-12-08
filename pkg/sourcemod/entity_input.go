package sourcemod

func newEntityInput(name, variant string) entityInput {
	return entityInput{name: name, variant: variant}
}

// entityInput is an input the plugin sent with AcceptEntityInput.
type entityInput struct {
	name    string
	variant string // value of the SetVariant* call before it, or ""
}
