package sourcemod

func newPluginIdentity(filename string) *pluginIdentity {
	return &pluginIdentity{filename: filename}
}

// pluginIdentity is what the plugin's own Handle (GetMyHandle) refers to.
type pluginIdentity struct {
	filename string // the plugin's file, relative to the plugins folder
}
