package onesocks

import (
	"context"
	"net"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/transport/onesocks"
	"github.com/sagernet/sing-box/transport/privaddr"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

func RegisterOutbound(registry *outbound.Registry) {
	outbound.Register[option.OneSocksOutboundOptions](registry, "onesocks", NewOutbound)
	outbound.Register[option.OneSocksOutboundOptions](registry, "os", NewOutbound)
}

var _ adapter.Outbound = (*Outbound)(nil)

type Outbound struct {
	outbound.Adapter
	dialer     N.Dialer
	serverAddr M.Socksaddr
	key        []byte
	hmac       []byte
	padding    onesocks.PaddingRange
}

func NewOutbound(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options option.OneSocksOutboundOptions) (adapter.Outbound, error) {
	if options.Password == "" {
		return nil, E.New("onesocks: password is required")
	}
	keySize, err := onesocks.CipherKeySize(options.Cipher)
	if err != nil {
		return nil, err
	}
	paddingRange, err := onesocks.ParsePadding(options.PaddingLen)
	if err != nil {
		return nil, err
	}
	outboundDialer, err := dialer.New(ctx, options.DialerOptions, options.ServerIsDomain())
	if err != nil {
		return nil, err
	}
	return &Outbound{
		Adapter:    outbound.NewAdapterWithDialerOptions("onesocks", tag, []string{N.NetworkTCP}, options.DialerOptions),
		dialer:     outboundDialer,
		serverAddr: options.ServerOptions.Build(),
		key:        onesocks.PasswordKey(options.Password, keySize),
		hmac:       onesocks.PasswordHMAC(options.Password),
		padding:    paddingRange,
	}, nil
}

func (o *Outbound) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	if network != N.NetworkTCP {
		return nil, E.New("onesocks: UDP is not supported")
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
	streamConn, err := onesocks.Dial(conn, o.key, o.hmac, o.padding, address)
	if err != nil {
		conn.Close()
		return nil, E.Cause(err, "onesocks: handshake")
	}
	return streamConn, nil
}

func (o *Outbound) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return nil, E.New("onesocks: UDP is not supported")
}
