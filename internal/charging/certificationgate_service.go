package charging

import "errors"

var ErrCertificationGateState = errors.New("invalid certificationgate state")

type CertificationGateState struct {
	Mitigated, ProtocolOK, CableOK, ThermalOK, PowerOK bool
	Status                                             string
}

func (s CertificationGateState) CanCertify() bool {
	return s.Mitigated && s.ProtocolOK && s.CableOK && s.ThermalOK && s.PowerOK
}
