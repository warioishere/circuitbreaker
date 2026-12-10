#!/bin/bash

# Builds circuitbreaker from this checkout and runs it as a container next to
# a btcpayserver-docker deployment that uses lnd.
#
# The lnd container of btcpayserver-docker keeps tls.cert and admin.macaroon
# in the root of its data volume and serves grpc on lnd_bitcoin:10009 inside
# the compose network. This script looks up that volume and network on the
# running lnd container, mounts the volume read-only and joins the network.
#
# The web ui has no authentication. It is published on localhost only by
# default; reach it through an ssh tunnel:
#   ssh -L 9235:127.0.0.1:9235 <server>
#
# Settings (environment variables):
#   LND_CONTAINER         name of the lnd container
#   LND_HOST              host:port of lnd grpc inside the compose network
#   CIRCUITBREAKER_NAME   name of the circuitbreaker container
#   CIRCUITBREAKER_BIND   host address:port the web ui is published on
#   CIRCUITBREAKER_IMAGE  tag of the image that is built

set -euo pipefail

LND_CONTAINER="${LND_CONTAINER:-btcpayserver_lnd_bitcoin}"
LND_HOST="${LND_HOST:-lnd_bitcoin:10009}"
CIRCUITBREAKER_NAME="${CIRCUITBREAKER_NAME:-circuitbreaker}"
CIRCUITBREAKER_BIND="${CIRCUITBREAKER_BIND:-127.0.0.1:9235}"
CIRCUITBREAKER_IMAGE="${CIRCUITBREAKER_IMAGE:-circuitbreaker:local}"

repo_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if ! docker inspect "$LND_CONTAINER" >/dev/null 2>&1; then
    echo "lnd container '$LND_CONTAINER' not found. Is btcpayserver-docker running with lnd?" >&2
    exit 1
fi

lnd_volume="$(docker inspect -f \
    '{{range .Mounts}}{{if eq .Destination "/data"}}{{.Name}}{{end}}{{end}}' \
    "$LND_CONTAINER")"
if [ -z "$lnd_volume" ]; then
    echo "No volume mounted at /data in '$LND_CONTAINER'." >&2
    exit 1
fi

lnd_network="$(docker inspect -f \
    '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}' \
    "$LND_CONTAINER" | head -n 1)"
if [ -z "$lnd_network" ]; then
    echo "'$LND_CONTAINER' is not attached to a docker network." >&2
    exit 1
fi

echo "lnd volume:  $lnd_volume"
echo "lnd network: $lnd_network"

docker build \
    --build-arg BUILD_VERSION="$(git -C "$repo_dir" describe --tags --always --dirty)" \
    -t "$CIRCUITBREAKER_IMAGE" "$repo_dir"

if docker inspect "$CIRCUITBREAKER_NAME" >/dev/null 2>&1; then
    docker rm -f "$CIRCUITBREAKER_NAME" >/dev/null
fi

docker run -d \
    --name "$CIRCUITBREAKER_NAME" \
    --restart unless-stopped \
    --network "$lnd_network" \
    -v "$lnd_volume:/lnd:ro" \
    -v "${CIRCUITBREAKER_NAME}_datadir:/data" \
    -p "$CIRCUITBREAKER_BIND:9235" \
    "$CIRCUITBREAKER_IMAGE" \
    --rpcserver "$LND_HOST" \
    --tlscertpath /lnd/tls.cert \
    --macaroonpath /lnd/admin.macaroon \
    --configdir /data \
    --httplisten 0.0.0.0:9235

echo "circuitbreaker started, web ui on http://$CIRCUITBREAKER_BIND"
echo "Logs: docker logs -f $CIRCUITBREAKER_NAME"
