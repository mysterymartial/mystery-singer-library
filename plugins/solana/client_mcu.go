//go:build tinygo
// +build tinygo

package solana

func (p *Plugin) initClient(rpcURL string) error {
	// On MCU builds, outbound RPC is typically not available. Signing still works.
	p.jrpcClient = nil
	return nil
}





