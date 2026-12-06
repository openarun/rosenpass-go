package protocol

import (
	"bytes"
	"testing"
)

type fakeClock struct{ t float64 }

func (c *fakeClock) now() float64 { return c.t }

func TestPollInitiateRetransmitAndExpire(t *testing.T) {
	p := newPair(t, V03, V03, nil, nil, OskDomainSeparator{}, OskDomainSeparator{})
	clk := &fakeClock{t: 1000}
	p.a.Now = clk.now

	// A fresh peer wants an initiation, once.
	res := p.a.Poll()
	if res.Kind != PollSendInitiation || res.Peer != p.aPeer {
		t.Fatalf("first poll = %+v, want SendInitiation", res)
	}
	if res := p.a.Poll(); res.Kind != PollSleep {
		t.Fatalf("poll after unanswered request = %+v, want Sleep", res)
	}

	n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
	if err != nil {
		t.Fatal(err)
	}
	first := append([]byte(nil), p.txA[:n]...)

	// The first retransmission is due within 0.25..0.5 seconds.
	res = p.a.Poll()
	if res.Kind != PollSleep || res.Sleep <= 0 || res.Sleep > 0.5+EventGrace {
		t.Fatalf("poll after initiation = %+v, want short sleep", res)
	}
	clk.t += 0.6
	res = p.a.Poll()
	if res.Kind != PollSendRetransmission {
		t.Fatalf("poll = %+v, want SendRetransmission", res)
	}
	buf := make([]byte, 2500)
	m, err := p.a.RetransmitHandshake(res.Peer, buf)
	if err != nil || !bytes.Equal(buf[:m], first) {
		t.Fatalf("retransmission differs from original (err=%v)", err)
	}

	// Delays grow but are capped at RetransmitDelayEnd*(1±0.5)/... = <= 10s.
	var last float64
	for i := 0; i < 10; i++ {
		res = p.a.Poll()
		if res.Kind != PollSleep {
			t.Fatalf("poll = %+v, want Sleep", res)
		}
		if res.Sleep > RetransmitDelayEnd*RetransmitDelayJitter*2+EventGrace {
			t.Fatalf("retransmit delay %v too long", res.Sleep)
		}
		last = res.Sleep
		clk.t += res.Sleep + 0.001
		if r := p.a.Poll(); r.Kind != PollSendRetransmission {
			t.Fatalf("poll = %+v, want SendRetransmission", r)
		}
	}
	if last < 1 {
		t.Fatalf("retransmit delay did not grow: %v", last)
	}

	// After RejectAfterTime the handshake is dropped silently and A asks
	// for a new initiation.
	clk.t += RejectAfterTime
	res = p.a.Poll()
	if res.Kind != PollSendInitiation {
		t.Fatalf("poll after expiry = %+v, want SendInitiation", res)
	}
	if p.a.Peer(p.aPeer).Handshake != nil {
		t.Fatal("expired handshake was not erased")
	}
}

func TestPollRekeyAndDeleteKey(t *testing.T) {
	p := newPair(t, V02, V02, nil, nil, OskDomainSeparator{}, OskDomainSeparator{})
	clkA, clkB := &fakeClock{t: 5000}, &fakeClock{t: 5000}
	p.a.Now, p.b.Now = clkA.now, clkB.now

	n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.b.HandleMsg(p.txA[:n], p.txB)
	if err != nil {
		t.Fatal(err)
	}
	res2, err := p.a.HandleMsg(p.txB[:res.RespLen], p.txA)
	if err != nil || !res2.Exchanged {
		t.Fatalf("RespHello: %v %+v", err, res2)
	}
	res3, err := p.b.HandleMsg(p.txA[:res2.RespLen], p.txB)
	if err != nil || !res3.Exchanged {
		t.Fatalf("InitConf: %v %+v", err, res3)
	}
	if _, err := p.a.HandleMsg(p.txB[:res3.RespLen], p.txA); err != nil {
		t.Fatal(err)
	}

	// Handshake complete: A (initiator) has nothing to retransmit anymore.
	if p.a.Peer(p.aPeer).Handshake != nil {
		t.Fatal("handshake not cleared by EmptyData")
	}
	for _, s := range []*CryptoServer{p.a, p.b} {
		if r := s.Poll(); r.Kind != PollSleep {
			t.Fatalf("poll after exchange = %+v", r)
		}
	}

	// B was responder: rekeys after 120s. A was initiator: after 130s.
	clkB.t += RekeyAfterTimeResponder + 0.01
	if r := p.b.Poll(); r.Kind != PollSendInitiation {
		t.Fatalf("responder poll after %vs = %+v", RekeyAfterTimeResponder, r)
	}
	clkA.t += RekeyAfterTimeResponder + 0.01
	if r := p.a.Poll(); r.Kind != PollSleep {
		t.Fatalf("initiator rekeyed too early: %+v", r)
	}
	clkA.t += RekeyAfterTimeInitiator - RekeyAfterTimeResponder
	if r := p.a.Poll(); r.Kind != PollSendInitiation {
		t.Fatalf("initiator poll after %vs = %+v", RekeyAfterTimeInitiator, r)
	}

	// The session is deleted after RejectAfterTime.
	clkA.t += RejectAfterTime
	var sawDelete bool
	for i := 0; i < 5; i++ {
		r := p.a.Poll()
		if r.Kind == PollDeleteKey {
			sawDelete = true
			break
		}
	}
	if !sawDelete {
		t.Fatal("no DeleteKey after RejectAfterTime")
	}
	if _, err := p.a.OSK(p.aPeer); err == nil {
		t.Fatal("OSK still available after DeleteKey")
	}
}

func TestRetransmitWithoutHandshake(t *testing.T) {
	p := newPair(t, V02, V02, nil, nil, OskDomainSeparator{}, OskDomainSeparator{})
	if _, err := p.a.RetransmitHandshake(p.aPeer, make([]byte, 2500)); err == nil {
		t.Fatal("expected error")
	}
}
