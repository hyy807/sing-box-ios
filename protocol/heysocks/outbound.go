package heysocks

import (
	"context"
	"net"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/transport/privaddr"
	"github.com/sagernet/sing-box/transport/xstream"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

func RegisterOutbound(registry *outbound.Registry) {
	outbound.Register[option.HeysocksOutboundOptions](registry, "heysocks", NewOutbound)
	outbound.Register[option.HeysocksOutboundOptions](registry, "xstream", NewOutbound)
	outbound.Register[option.HeysocksOutboundOptions](registry, "xhttp", NewOutbound)
	outbound.Register[option.HeysocksOutboundOptions](registry, "just4test", NewOutbound)
}

var _ adapter.Outbound = (*Outbound)(nil)

type Outbound struct {
	outbound.Adapter
	dialer     N.Dialer
	serverAddr M.Socksaddr
	config     xstream.Config
}

func NewOutbound(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options option.HeysocksOutboundOptions) (adapter.Outbound, error) {
	seed, extraHex, err := xstream.ParsePassword(options.Password)
	if err != nil {
		return nil, err
	}
	outboundDialer, err := dialer.New(ctx, options.DialerOptions, options.ServerIsDomain())
	if err != nil {
		return nil, err
	}
	return &Outbound{
		Adapter:    outbound.NewAdapterWithDialerOptions("heysocks", tag, []string{N.NetworkTCP}, options.DialerOptions),
		dialer:     outboundDialer,
		serverAddr: options.ServerOptions.Build(),
		config: xstream.Config{
			Seed:       seed,
			ExtraHex:   extraHex,
			FakeTCPHex: options.Decoy(),
		},
	}, nil
}

func (o *Outbound) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	if network != N.NetworkTCP {
		return nil, E.New("heysocks: UDP is not supported")
	}
	conn, err := o.dialer.DialContext(ctx, N.NetworkTCP, o.serverAddr)
	if err != nil {
		return nil, E.Cause(err, "connect to ", o.serverAddr)
	}
	address, err := privaddr.Encode(destination.Addr, destination.Fqdn, destination.Port)
	if err != nil {
		conn.Close()
		return nil, err
	}
	firstBlock, encryptStream, block, ivOffset, err := xstream.BuildFirstBlock(o.config, address)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if _, err = conn.Write(firstBlock); err != nil {
		conn.Close()
		return nil, E.Cause(err, "heysocks: write first block")
	}
	return xstream.NewConn(conn, encryptStream, block, ivOffset), nil
}

func (o *Outbound) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return nil, E.New("heysocks: UDP is not supported")
}
