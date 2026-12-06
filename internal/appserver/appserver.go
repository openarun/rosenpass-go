// Package appserver runs the Rosenpass key exchange over UDP.
//
// It owns the UDP sockets, feeds incoming datagrams to the protocol
// CryptoServer, reacts to its poll results (initiate, retransmit, delete
// key), and publishes exchanged keys: it writes them base64-encoded to the
// peer's outfile, announces them on standard output with a line
//
//	output-key peer <b64 peer id> key-file "<path>" exchanged|stale
//
// and hands them to WireGuard through a broker.
package appserver

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"sync"
	"time"

	"rosenpass-go/internal/broker"
	"rosenpass-go/internal/config"
	"rosenpass-go/internal/keyfile"
	"rosenpass-go/internal/msgs"
	"rosenpass-go/internal/protocol"
)

// BrokerPeer says how to hand keys of a peer to WireGuard.
type BrokerPeer struct {
	Broker broker.Broker
	Config broker.PeerConfig
}

// PeerConfig describes a peer to exchange keys with.
type PeerConfig struct {
	// PSK is the optional pre-shared key.
	PSK *[keyfile.SymKeyLen]byte
	// PublicKey is the static public key of the peer.
	PublicKey []byte
	// Outfile, if not empty, receives the exchanged keys (base64).
	Outfile string
	// Broker, if not nil, receives the exchanged keys.
	Broker *BrokerPeer
	// Endpoint is an optional "host:port"; if set we initiate handshakes.
	Endpoint string
	// Version is the protocol version spoken with the peer.
	Version protocol.Version
	// OSK is the OSK domain separator.
	OSK protocol.OskDomainSeparator
	// WGBinding is the WireGuard key binding (V03).
	WGBinding *protocol.WireGuardKeyBinding
}

// Options configures a Server.
type Options struct {
	SecretKey []byte
	PublicKey []byte
	// Listen are the addresses to bind. If empty, one wildcard socket with a
	// random port is bound.
	Listen []netip.AddrPort
	// Verbose enables informational logging about exchanged keys.
	Verbose bool
	// Stdout receives the output-key lines; os.Stdout if nil.
	Stdout io.Writer
	// EnableDoSPermanently makes the server act as if permanently under
	// load, which is meant for tests of the cookie DoS mitigation.
	EnableDoSPermanently bool

	// API configures the opt-in unix socket API. If it has any source, the
	// server may be started without a keypair (SecretKey and PublicKey nil):
	// it then idles, dropping protocol messages, until a keypair has been
	// supplied through the API.
	API config.API
	// Broker is the replaceable PSK broker the peers use; it is what the
	// AddPskBroker API call replaces. Without it that call fails.
	Broker *broker.Swappable
}

// Under-load detection, as in the Rust app server: every
// durationUpdateUnderLoadStatus the share of polls that did not have to block
// is computed; above underLoadRatio the server is under load.
const (
	underLoadRatio                = 0.5
	durationUpdateUnderLoadStatus = 500 * time.Millisecond
)

// loadTracker keeps the statistics for under-load detection.
type loadTracker struct {
	underLoad    bool
	lastUpdate   time.Time
	blockingPoll int
	nonBlocking  int
}

// update re-evaluates the load status if the update interval has passed;
// pending is the number of received but not yet processed packets.
func (l *loadTracker) update(now time.Time, pending int, permanent bool) {
	if permanent {
		l.underLoad = true
		return
	}
	if now.Sub(l.lastUpdate) <= durationUpdateUnderLoadStatus {
		return
	}
	l.lastUpdate = now
	total := l.blockingPoll + l.nonBlocking
	var ratio float64
	switch {
	case total > 0:
		ratio = float64(l.nonBlocking) / float64(total)
	case pending > 0:
		// There were no polls, but packets are waiting: under load.
		ratio = 1.0
	}
	l.underLoad = ratio > underLoadRatio
	l.blockingPoll, l.nonBlocking = 0, 0
}

type endpoint struct {
	sock int
	addr netip.AddrPort
}

type appPeer struct {
	cfg      PeerConfig
	ptr      protocol.PeerPtr
	current  *endpoint
	scoutOff int
}

type packet struct {
	data []byte
	from endpoint
}

// Server is the application server. Run drives all state from one goroutine.
type Server struct {
	opts    Options
	crypto  *protocol.CryptoServer
	socks   []*net.UDPConn
	peers   []*appPeer
	stdout  io.Writer
	load    loadTracker
	closeMu sync.Once
	dynamic
}

// New binds the sockets and creates the crypto server.
func New(opts Options) (*Server, error) {
	// Without a keypair the crypto server is only created when the keypair
	// arrives through the API.
	var crypto *protocol.CryptoServer
	if opts.SecretKey != nil || opts.PublicKey != nil || !opts.API.HasSources() {
		var err error
		crypto, err = protocol.NewCryptoServer(opts.SecretKey, opts.PublicKey)
		if err != nil {
			return nil, err
		}
	}
	s := &Server{opts: opts, crypto: crypto, stdout: opts.Stdout}
	s.dynamic.init()
	s.load.lastUpdate = time.Now()
	if s.stdout == nil {
		s.stdout = os.Stdout
	}

	if len(opts.Listen) == 0 {
		c, err := net.ListenUDP("udp", &net.UDPAddr{})
		if err != nil {
			return nil, fmt.Errorf("No sockets to listen on: %w", err)
		}
		s.socks = append(s.socks, c)
	}
	for _, a := range opts.Listen {
		network := "udp"
		if a.Addr().Is4() {
			network = "udp4"
		}
		c, err := net.ListenUDP(network, net.UDPAddrFromAddrPort(a))
		if err != nil {
			s.Close()
			return nil, fmt.Errorf("could not bind %s: %w", a, err)
		}
		s.socks = append(s.socks, c)
	}
	if err := s.startAPI(); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// Addrs returns the local addresses of the listen sockets.
func (s *Server) Addrs() []netip.AddrPort {
	s.socksMu.Lock()
	socks := append([]*net.UDPConn(nil), s.socks...)
	s.socksMu.Unlock()
	out := make([]netip.AddrPort, len(socks))
	for i, c := range socks {
		out[i] = c.LocalAddr().(*net.UDPAddr).AddrPort()
	}
	return out
}

// Crypto returns the protocol server; it must not be used while Run runs. It
// is nil as long as no keypair was supplied through the API.
func (s *Server) Crypto() *protocol.CryptoServer { return s.crypto }

// AddPeer registers a peer. It must be called before Run.
func (s *Server) AddPeer(cfg PeerConfig) (int, error) {
	if s.crypto == nil {
		// No keypair yet: the peer is registered with the crypto server once
		// the keypair is supplied (installKeypair).
		ptr := protocol.PeerPtr(len(s.peers))
		s.peers = append(s.peers, &appPeer{cfg: cfg, ptr: ptr})
		return int(ptr), nil
	}
	var psk *[protocol.KeyLen]byte
	if cfg.PSK != nil {
		psk = (*[protocol.KeyLen]byte)(cfg.PSK)
	}
	ptr, err := s.crypto.AddPeer(psk, cfg.PublicKey, cfg.Version, cfg.OSK, cfg.WGBinding)
	if err != nil {
		return 0, err
	}
	if int(ptr) != len(s.peers) {
		return 0, errors.New("peer index out of sync")
	}
	s.peers = append(s.peers, &appPeer{cfg: cfg, ptr: ptr})
	return int(ptr), nil
}

// shutdownSockets closes listen sockets and the API. It is safe to call from
// a side goroutine to unblock Run; it does not touch crypto state.
func (s *Server) shutdownSockets() {
	s.closeMu.Do(func() {
		close(s.stopped)
		s.socksMu.Lock()
		s.socksClosed = true
		for _, c := range s.socks {
			c.Close()
		}
		s.socksMu.Unlock()
		s.closeAPI()
	})
}

// wipeCrypto zeroes crypto secrets. Call only when no HandleMsg/Poll is in
// flight (after the Run loop has exited, or when Run never started).
func (s *Server) wipeCrypto() {
	if s.crypto != nil {
		s.crypto.Close()
		s.crypto = nil
	}
}

// Close closes the sockets and zeroes crypto secrets.
func (s *Server) Close() {
	s.shutdownSockets()
	s.wipeCrypto()
}

// Run serves until ctx is done. It closes the sockets on return.
func (s *Server) Run(ctx context.Context) error {
	// Wipe secrets only after this goroutine leaves the event loop, so a
	// concurrent shutdownSockets from ctx cancellation cannot race HandleMsg.
	defer s.wipeCrypto()
	defer s.shutdownSockets()

	rx := make(chan packet, 64)
	var wg sync.WaitGroup
	s.beginRun(ctx, rx, &wg)
	// Unblock the readers on shutdown without touching crypto.
	go func() { <-ctx.Done(); s.shutdownSockets() }()
	defer wg.Wait()
	defer s.shutdownSockets()

	tx := make([]byte, msgs.MaxMessageLen)
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()

	for {
		if ctx.Err() != nil {
			return nil
		}
		s.runCommands()
		if s.crypto == nil {
			if !s.idle(ctx, rx) {
				return nil
			}
			continue
		}
		res := s.crypto.Poll()
		switch res.Kind {
		case protocol.PollDeleteKey:
			s.onDeleteKey(res.Peer)

		case protocol.PollSendInitiation:
			p := s.peers[res.Peer]
			if !s.hasEndpoint(p) {
				continue
			}
			n, err := s.crypto.InitiateHandshake(res.Peer, tx)
			if err != nil {
				slog.Error("could not initiate handshake", "err", err)
				continue
			}
			s.sendToPeer(p, tx[:n])

		case protocol.PollSendRetransmission:
			p := s.peers[res.Peer]
			if !s.hasEndpoint(p) {
				continue
			}
			n, err := s.crypto.RetransmitHandshake(res.Peer, tx)
			if err != nil {
				slog.Error("could not retransmit handshake", "err", err)
				continue
			}
			s.sendToPeer(p, tx[:n])

		case protocol.PollSleep:
			d := time.Duration(min(res.Sleep, 3600) * float64(time.Second))
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(d)
			// A packet that is already queued is a non-blocking poll; this is
			// what a server under load sees all the time.
			select {
			case pkt := <-rx:
				s.load.nonBlocking++
				s.load.update(time.Now(), len(rx), s.opts.EnableDoSPermanently)
				s.handlePacket(pkt, tx)
				continue
			default:
			}
			s.load.blockingPoll++
			select {
			case <-ctx.Done():
				return nil
			case <-timer.C:
			case fn := <-s.cmds:
				fn()
			case pkt := <-rx:
				s.handlePacket(pkt, tx)
			}
			s.load.update(time.Now(), len(rx), s.opts.EnableDoSPermanently)
		}
	}
}

func (s *Server) verbose() bool { return s.opts.Verbose }

func (s *Server) handlePacket(pkt packet, tx []byte) {
	var res protocol.HandleMsgResult
	var err error
	if s.load.underLoad {
		hostID, herr := EncodeHostID(pkt.from.sock, pkt.from.addr)
		if herr != nil {
			if s.verbose() {
				slog.Info("dropping under-load message: could not encode host id", "from", pkt.from.addr, "err", herr)
			}
			return
		}
		res, err = s.crypto.HandleMsgUnderLoad(pkt.data, tx, hostID)
	} else {
		res, err = s.crypto.HandleMsg(pkt.data, tx)
	}
	if err != nil {
		if s.verbose() {
			slog.Info("error processing incoming message", "from", pkt.from.addr, "err", err)
		}
		return
	}
	if res.RespLen > 0 {
		s.sendTo(pkt.from, tx[:res.RespLen])
	}
	if res.Exchanged {
		p := s.peers[res.ExchangedWith]
		ep := pkt.from
		p.current = &ep
		osk, err := s.crypto.OSK(res.ExchangedWith)
		if err != nil {
			slog.Error("could not derive output key", "err", err)
			return
		}
		key := [keyfile.SymKeyLen]byte(osk)
		s.outputKey(p, "exchanged", &key)
	}
}

func (s *Server) onDeleteKey(ptr protocol.PeerPtr) {
	p := s.peers[ptr]
	key, err := keyfile.RandomSymKey()
	if err != nil {
		slog.Error("could not generate random key", "err", err)
		return
	}
	s.outputKey(p, "stale", key)
	// Connection lost, probably: go back to host discovery.
	if p.cfg.Endpoint != "" {
		p.current = nil
	}
}

// outputKey publishes key for the peer; why is "exchanged" or "stale".
func (s *Server) outputKey(p *appPeer, why string, key *[keyfile.SymKeyLen]byte) {
	pid, err := s.crypto.Peer(p.ptr).PIDT()
	if err != nil {
		slog.Error("could not compute peer id", "err", err)
		return
	}
	pidB64 := base64.StdEncoding.EncodeToString(pid[:])

	if s.verbose() {
		msg := "Exchanged key with peer"
		if why == "stale" {
			msg = "Erasing outdated key from peer"
		}
		slog.Info(msg + " " + pidB64)
	}

	if of := p.cfg.Outfile; of != "" {
		if err := keyfile.StoreSymKeyB64(of, key); err != nil {
			slog.Error("could not write output key", "file", of, "err", err)
		} else {
			// Intentionally stdout: this lets other programs detect a
			// successful key exchange.
			fmt.Fprintf(s.stdout, "output-key peer %s key-file %q %s\n", pidB64, of, why)
			if f, ok := s.stdout.(interface{ Sync() error }); ok {
				_ = f.Sync()
			}
		}
	}

	if b := p.cfg.Broker; b != nil {
		if err := b.Broker.SetPSK(b.Config, key); err != nil {
			slog.Error("could not set wireguard psk", "err", err)
		}
	} else if p.cfg.Outfile == "" {
		slog.Warn("No broker peer found for peer", "peer", int(p.ptr))
	}
}

// ---- networking -------------------------------------------------------------

func (s *Server) hasEndpoint(p *appPeer) bool {
	return p.current != nil || p.cfg.Endpoint != ""
}

// canReach reports whether socket i can send to addr.
func (s *Server) canReach(i int, addr netip.AddrPort) bool {
	local := s.socks[i].LocalAddr().(*net.UDPAddr).AddrPort().Addr()
	if local.IsUnspecified() {
		return local.Is6() || addr.Addr().Is4()
	}
	return local.Is4() == addr.Addr().Is4()
}

func (s *Server) sendTo(ep endpoint, msg []byte) {
	if _, err := s.socks[ep.sock].WriteToUDPAddrPort(msg, ep.addr); err != nil {
		slog.Warn("could not send message", "to", ep.addr, "err", err)
	}
}

// sendToPeer sends to the peer's known address, or else to the addresses its
// configured endpoint resolves to.
func (s *Server) sendToPeer(p *appPeer, msg []byte) {
	if p.current != nil {
		s.sendTo(*p.current, msg)
		return
	}
	addrs, err := config.ResolveEndpoint(p.cfg.Endpoint)
	if err != nil {
		slog.Warn("could not resolve endpoint", "endpoint", p.cfg.Endpoint, "err", err)
		return
	}
	// Scout: use the addresses in turn, so that an unreachable one does not
	// block the others.
	for k := range addrs {
		addr := addrs[(p.scoutOff+k)%len(addrs)]
		for i := range s.socks {
			if s.canReach(i, addr) {
				s.sendTo(endpoint{sock: i, addr: addr}, msg)
				break
			}
		}
	}
	p.scoutOff++
}
