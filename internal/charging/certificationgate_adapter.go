package charging

func ApplyCertificationGate(state CertificationGateState) CertificationGateState {
	if state.CanCertify() {
		state.Status = "certified"
		return state
	}
	state.Status = "retest_required"
	return state
}
func IsCertificationGateReady(state CertificationGateState) bool { return state.Status == "certified" }
