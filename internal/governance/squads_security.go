package governance

import "os"

// SecurityProtocolStatus, MIOS Blockchain Güvenlik Protokolü
// kapsamında Squads işlemleri için gerekli çevresel kontrolleri özetler.
type SecurityProtocolStatus struct {
	PrivateRPC  bool `json:"private_rpc"`
	MEVGuard    bool `json:"mev_guard"`
	MultiSig    bool `json:"multi_sig"`
	TwoStage    bool `json:"two_stage"`
	ImmutableLog bool `json:"immutable_log"`
}

// CheckSecurityProtocol, gerekli güvenlik önkoşullarının yapılandırılıp
// yapılandırılmadığını kontrol eder.
func CheckSecurityProtocol() SecurityProtocolStatus {
	return SecurityProtocolStatus{
		PrivateRPC:   os.Getenv("MIOS_SQUADS_PRIVATE_RPC") != "",
		MEVGuard:     os.Getenv("MIOS_SQUADS_MEV_GUARD") == "enabled" || os.Getenv("MIOS_SQUADS_MEV_GUARD") == "true",
		MultiSig:     true, // Squads V4 zaten multi-sig
		TwoStage:     true, // Squads V4 zaten proposal + approval + execute
		ImmutableLog: os.Getenv("MIOS_IMMUTABLE_LOG") != "",
	}
}
