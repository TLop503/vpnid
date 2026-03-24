package vpnid

import (
	"fmt"
	"net"
	"net/netip"

	"github.com/yl2chen/cidranger"
)

// configEntry represents one line in the config file: name -> path.
type configEntry struct {
	Name string
	Path string
}

type treeEntry struct {
	Prefix   netip.Prefix
	Provider string
}

// Network implements RangerEntry using net.IPNet.
func (t treeEntry) Network() net.IPNet {
	return net.IPNet{
		IP:   t.Prefix.Addr().AsSlice(),
		Mask: net.CIDRMask(t.Prefix.Bits(), t.Prefix.Addr().BitLen()),
	}
}

var VpnIDRanger cidranger.Ranger

// NewRanger builds and returns a vpn ranger from the provided config file path.
func NewRanger(configPath string) (cidranger.Ranger, error) {
	return initialize(configPath)
}

// InitializeVpnID initializes the VPN identification ranger from a default config file at ./"vpnid_config.txt"
func InitializeVpnID() {
	ranger, err := NewRanger("vpnid_config.txt")
	if err != nil {
		panic("failed to initialize VPN ID: " + err.Error())
	}
	VpnIDRanger = ranger
	fmt.Println("VPN ID ranger initialized successfully")
}
