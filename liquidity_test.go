package main

import (
	"context"
	"testing"

	"github.com/lightningnetwork/lnd/routing/route"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

// TestLiquidityGuard tests that reservations are deducted from the balance
// until lnd reports the htlc as committed.
func TestLiquidityGuard(t *testing.T) {
	var (
		ctx   = context.Background()
		peer  = route.Vertex{4}
		other = route.Vertex{5}
		limit = outgoingMinBalance{peer: peer, percent: 25}

		key0 = circuitKey{channel: 2, htlc: 0}
		key1 = circuitKey{channel: 2, htlc: 1}
		key2 = circuitKey{channel: 2, htlc: 2}
		key3 = circuitKey{channel: 2, htlc: 3}
	)

	client := newLndclientMock(nil, nil)
	client.setLiquidity(peer, &peerLiquidity{
		capacity:     1_000_000,
		localBalance: 400_000,
	}, nil)
	client.setLiquidity(other, &peerLiquidity{
		capacity:     1_000_000,
		localBalance: 400_000,
	}, nil)

	guard := newLiquidityGuard(client, zaptest.NewLogger(t).Sugar())

	// 150k can go out. Two htlcs use it up exactly.
	require.True(t, guard.reserve(ctx, key0, limit, 50_000_000))
	require.True(t, guard.reserve(ctx, key1, limit, 100_000_000))
	require.False(t, guard.reserve(ctx, key2, limit, 1))

	// Reservations for one peer do not count for another.
	otherLimit := outgoingMinBalance{peer: other, percent: 25}
	require.True(t, guard.reserve(ctx, key3, otherLimit, 150_000_000))

	// Lnd commits the first htlc. It is deducted from the balance and not
	// counted a second time as a reservation: with the 100k reservation of
	// the second htlc, exactly the minimum is left.
	client.setLiquidity(peer, &peerLiquidity{
		capacity:     1_000_000,
		localBalance: 350_000,
		committedForwards: map[circuitKey]struct{}{
			key0: {},
		},
	}, nil)
	require.False(t, guard.reserve(ctx, key2, limit, 1))

	// The second htlc fails before it is committed. Its amount is free again.
	guard.release(key1)
	require.False(t, guard.reserve(ctx, key2, limit, 100_000_001))
	require.True(t, guard.reserve(ctx, key2, limit, 100_000_000))
}
