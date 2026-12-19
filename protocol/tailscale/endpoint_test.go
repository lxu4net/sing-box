//go:build with_tailscale

package tailscale

import (
	"runtime"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/control"
)

type testNetworkManager struct {
	adapter.NetworkManager
}

func (testNetworkManager) InterfaceMonitor() tun.DefaultInterfaceMonitor { return nil }
func (testNetworkManager) InterfaceFinder() control.InterfaceFinder      { return nil }

func TestSystemTunOptions(t *testing.T) {
	endpoint := &Endpoint{network: testNetworkManager{}}
	options := endpoint.systemTunOptions("test0", 1280)
	if got, want := options.EXP_MultiPendingPackets, runtime.GOOS == "darwin" || runtime.GOOS == "ios"; got != want {
		t.Errorf("EXP_MultiPendingPackets = %v, want %v", got, want)
	}
}
