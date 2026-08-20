package charging

import "testing"

func TestVoltForge06(t *testing.T) {
	state := ApplyCertificationGate(CertificationGateState{Mitigated: true, ProtocolOK: true, CableOK: true, ThermalOK: false, PowerOK: true})
	if IsCertificationGateReady(state) || state.Status != "retest_required" {
		t.Fatalf("unsafe state was certified: %+v", state)
	}
}
