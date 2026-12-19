package main

import (
	"context"
	"sync"

	"github.com/btcsuite/btcd/btcutil/v2"
	"github.com/lightningnetwork/lnd/lnwire"
	"github.com/lightningnetwork/lnd/routing/route"
	"go.uber.org/zap"
)

// outgoingMinBalance is the minimum local balance that applies to a htlc
// because of the peer it is forwarded out to.
type outgoingMinBalance struct {
	peer    route.Vertex
	percent int64
}

type liquidityReservation struct {
	peer route.Vertex
	amt  lnwire.MilliSatoshi
}

// liquidityGuard enforces the minimum local balance of outgoing peers. Lnd
// deducts a forwarded htlc from the local balance only once it is part of the
// local commitment. The guard therefore keeps every htlc it lets through as a
// reservation and deducts the ones that are not committed yet, so that a burst
// of htlcs cannot pass on the same balance.
type liquidityGuard struct {
	lnd lndclient
	log *zap.SugaredLogger

	// checkMu serializes reserve calls, so that the balance read from lnd and
	// the reservation made on it form one step.
	checkMu sync.Mutex

	// mu guards reservations, which are keyed by incoming circuit.
	mu           sync.Mutex
	reservations map[circuitKey]liquidityReservation
}

func newLiquidityGuard(lnd lndclient, log *zap.SugaredLogger) *liquidityGuard {
	return &liquidityGuard{
		lnd:          lnd,
		log:          log,
		reservations: make(map[circuitKey]liquidityReservation),
	}
}

// reserve reports whether the htlc can be forwarded without pushing the local
// balance with the outgoing peer below the minimum. If so, the amount is
// reserved until release is called for the same incoming circuit. Balances are
// summed over all channels with the peer, because lnd is free to forward over
// a different channel to the same peer than the requested one.
//
// If the balance cannot be read from lnd, the htlc is not allowed.
func (g *liquidityGuard) reserve(ctx context.Context, key circuitKey,
	limit outgoingMinBalance, amt lnwire.MilliSatoshi) bool {

	g.checkMu.Lock()
	defer g.checkMu.Unlock()

	liquidity, err := g.lnd.getPeerLiquidity(ctx, limit.peer)
	if err != nil {
		g.log.Errorw("Cannot read outgoing peer balance",
			"peer", limit.peer.String(), "err", err)

		return false
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	var uncommitted lnwire.MilliSatoshi
	for reservedKey, reservation := range g.reservations {
		if reservation.peer != limit.peer {
			continue
		}

		if _, ok := liquidity.committedForwards[reservedKey]; ok {
			continue
		}

		uncommitted += reservation.amt
	}

	localMsat := lnwire.NewMSatFromSatoshis(liquidity.localBalance)
	minMsat := lnwire.NewMSatFromSatoshis(
		liquidity.capacity * btcutil.Amount(limit.percent) / 100,
	)

	if localMsat < minMsat+uncommitted+amt {
		return false
	}

	g.reservations[key] = liquidityReservation{
		peer: limit.peer,
		amt:  amt,
	}

	return true
}

// release drops the reservation of a htlc that is resolved.
func (g *liquidityGuard) release(key circuitKey) {
	g.mu.Lock()
	defer g.mu.Unlock()

	delete(g.reservations, key)
}
