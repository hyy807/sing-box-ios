package option

// HeysocksFakeNet mirrors the provider's `fake-net: {tcp, udp}` block. Only the
// TCP decoy header is used; the UDP half exists for schema parity.
type HeysocksFakeNet struct {
	TCP string `json:"tcp,omitempty"`
	UDP string `json:"udp,omitempty"`
}

// HeysocksOutboundOptions is the `type: heysocks` (a.k.a. xhttp / xstream)
// outbound: raw TCP, decoy header, MD5 token and one AES-CTR stream per
// direction. No TLS is involved even though the vendor payload carries
// servername / ALPN fields.
type HeysocksOutboundOptions struct {
	DialerOptions
	ServerOptions
	// Password is "<seed>:<hex key>"; the seed feeds MD5(seed+salt) and the AES
	// key, the hex half is the per-node key material.
	Password string `json:"password"`
	// FakeNetTCP is the decoy TCP header, hex encoded (128 bytes when padded).
	FakeNetTCP string           `json:"fake-net-tcp,omitempty"`
	FakeNet    *HeysocksFakeNet `json:"fake-net,omitempty"`
}

// Decoy returns the decoy TCP header from either accepted spelling.
func (o HeysocksOutboundOptions) Decoy() string {
	if o.FakeNet != nil && o.FakeNet.TCP != "" {
		return o.FakeNet.TCP
	}
	return o.FakeNetTCP
}

// OneSocksOutboundOptions is the `type: onesocks` (a.k.a. `os`) outbound:
// password protected AES-CTR framing over plain TCP.
type OneSocksOutboundOptions struct {
	DialerOptions
	ServerOptions
	Password   string `json:"password"`
	Cipher     string `json:"cipher,omitempty"`
	PaddingLen string `json:"padding-len,omitempty"`
}
