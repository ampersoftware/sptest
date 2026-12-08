package smx

import "testing"

func TestPubvar_HoldsItsNameAndAddress(t *testing.T) {
	if v := newPubvar("MaxClients", 2276); v.Name != "MaxClients" || v.Address != 2276 {
		t.Errorf("pubvar = %+v", v)
	}
}
