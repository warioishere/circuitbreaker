package main

import (
	"context"
	"sync"

	"github.com/lightningnetwork/lnd/lnrpc/routerrpc"
	"github.com/lightningnetwork/lnd/routing/route"
)

var mockIdentity = route.Vertex{1, 2, 3}

var testChannels = map[uint64]*channel{
	2: {peer: route.Vertex{2}},
	3: {peer: route.Vertex{3}, initiator: true},
	4: {peer: route.Vertex{4}},
}

// outgoingKey is an outgoing cirucit key for a channel that is contained in our set of open
// test channels.
var outgoingKey = circuitKey{
	channel: 4,
	htlc:    3,
}

type lndclientMock struct {
	htlcEvents               chan *resolvedEvent
	htlcInterceptorRequests  chan *interceptedEvent
	htlcInterceptorResponses chan *interceptResponse

	channels       map[uint64]*channel
	closedChannels map[uint64]*channel

	liquidityLock sync.Mutex
	liquidity     map[route.Vertex]*peerLiquidity
	liquidityErr  error
}

func newLndclientMock(channels, closedChannels map[uint64]*channel) *lndclientMock {
	return &lndclientMock{
		htlcEvents:               make(chan *resolvedEvent),
		htlcInterceptorRequests:  make(chan *interceptedEvent),
		htlcInterceptorResponses: make(chan *interceptResponse),

		channels:       channels,
		closedChannels: closedChannels,
	}
}

func (l *lndclientMock) getInfo() (*info, error) {
	return &info{
		nodeKey: mockIdentity,
	}, nil
}

func (l *lndclientMock) listChannels() (map[uint64]*channel, error) {
	return l.channels, nil
}

func (l *lndclientMock) setLiquidity(peer route.Vertex,
	liquidity *peerLiquidity, err error) {

	l.liquidityLock.Lock()
	defer l.liquidityLock.Unlock()

	if l.liquidity == nil {
		l.liquidity = make(map[route.Vertex]*peerLiquidity)
	}
	l.liquidity[peer] = liquidity
	l.liquidityErr = err
}

func (l *lndclientMock) getPeerLiquidity(ctx context.Context,
	peer route.Vertex) (*peerLiquidity, error) {

	l.liquidityLock.Lock()
	defer l.liquidityLock.Unlock()

	if l.liquidityErr != nil {
		return nil, l.liquidityErr
	}

	liquidity, ok := l.liquidity[peer]
	if !ok {
		return &peerLiquidity{}, nil
	}

	return liquidity, nil
}

func (l *lndclientMock) listClosedChannels() (map[uint64]*channel, error) {
	return l.closedChannels, nil
}

func (l *lndclientMock) subscribeHtlcEvents(ctx context.Context) (
	htlcEventsClient, error) {

	return &htlcEventsMock{
		ctx:        ctx,
		htlcEvents: l.htlcEvents,
	}, nil
}

func (l *lndclientMock) htlcInterceptor(ctx context.Context) (
	htlcInterceptorClient, error) {

	return &htlcInterceptorMock{
		ctx:                      ctx,
		htlcInterceptorRequests:  l.htlcInterceptorRequests,
		htlcInterceptorResponses: l.htlcInterceptorResponses,
	}, nil
}

func (l *lndclientMock) getNodeAlias(key route.Vertex) (string, error) {
	return "alias-" + key.String()[:6], nil
}

func (l *lndclientMock) getPendingIncomingHtlcs(ctx context.Context, peer *route.Vertex) (
	map[route.Vertex]map[circuitKey]*inFlightHtlc, error) {

	htlcs := make(map[route.Vertex]map[circuitKey]*inFlightHtlc)

	for _, ch := range l.channels {
		htlcs[ch.peer] = make(map[circuitKey]*inFlightHtlc)
	}

	return htlcs, nil
}

type htlcEventsMock struct {
	ctx context.Context //nolint:containedctx
	routerrpc.Router_SubscribeHtlcEventsClient

	htlcEvents chan *resolvedEvent
}

func (h *htlcEventsMock) recv() (*resolvedEvent, error) {
	select {
	case event := <-h.htlcEvents:
		return event, nil

	case <-h.ctx.Done():
		return nil, h.ctx.Err()
	}
}

type htlcInterceptorMock struct {
	ctx context.Context //nolint:containedctx
	routerrpc.Router_HtlcInterceptorClient

	htlcInterceptorRequests  chan *interceptedEvent
	htlcInterceptorResponses chan *interceptResponse
}

func (h *htlcInterceptorMock) send(resp *interceptResponse) error {
	select {
	case h.htlcInterceptorResponses <- resp:
		return nil

	case <-h.ctx.Done():
		return h.ctx.Err()
	}
}

func (h *htlcInterceptorMock) recv() (*interceptedEvent, error) {
	select {
	case event := <-h.htlcInterceptorRequests:
		return event, nil

	case <-h.ctx.Done():
		return nil, h.ctx.Err()
	}
}
