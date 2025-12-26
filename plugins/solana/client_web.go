//go:build !tinygo
// +build !tinygo

package solana

import "github.com/mystery-singer/sui-walrus-seal-0g-signer/comm"

func (p *Plugin) initClient(rpcURL string) error {
	p.jrpcClient = comm.NewJRPCClient(rpcURL)
	return nil
}





