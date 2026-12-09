package sourcemod

import "testing"

func TestPluginIdentity_IsWhatThePluginsOwnHandleRefersTo(t *testing.T) {
	s := loadServer(t, ``, WithPluginFile("tool.smx"))

	identity, ok := s.handles.lookup(s.self)

	if self, isPlugin := identity.(*pluginIdentity); !ok || !isPlugin || self.filename != "tool.smx" {
		t.Errorf("handle %x = %v, want the plugin's identity for tool.smx", s.self, identity)
	}
}
