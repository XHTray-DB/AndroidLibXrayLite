package libv2ray

import (
	"errors"

	"github.com/xtls/xray-core/transport/internet/tcpspoofing"
)

// ConfigureTcpSpoofingRootHelper enables or disables the narrowly scoped helper used
// by Xray's TCP-Spoofing dialMode. AXNG calls this only while its root-mode service is
// active. The helper opens raw sockets as root and transfers their descriptors to the
// in-process core; it does not run the core as root.
func ConfigureTcpSpoofingRootHelper(helperPath string, enabled bool, bypassMark int32) error {
	if enabled && (helperPath == "" || bypassMark <= 0) {
		return errors.New("TCP-Spoofing root helper requires a path and positive output bypass mark")
	}
	return tcpspoofing.ConfigureRootHelper(helperPath, enabled, uint32(bypassMark))
}

// StopTcpSpoofingRootHelper releases cached privileged raw sockets after the Xray
// controller has completed its stop operation. A subsequent root-mode start can
// configure and acquire a fresh broker session.
func StopTcpSpoofingRootHelper() {
	tcpspoofing.Stop()
}
