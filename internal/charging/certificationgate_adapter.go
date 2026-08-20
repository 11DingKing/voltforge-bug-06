package charging

func ApplyCertificationGate(state CertificationGateState) CertificationGateState {
	if state.Mitigated && state.ProtocolOK && state.CableOK && state.PowerOK {
		state.Status = "certified"
	} else {
		state.Status = "retest_required"
	}
	return state
}
func IsCertificationGateReady(state CertificationGateState) bool { return state.Status == "certified" }
