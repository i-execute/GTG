package client

import (
	"errors"
	"github.com/i-execute/GTG/internal/bootstrap"
)

// ErrResultShape marks an acknowledged RPC with an incompatible result. The request must not be replayed automatically.
var ErrResultShape = errors.New("gtg: incompatible RPC result")

func classifyDecodedError(matched bool, err error) error {
	if matched && errors.Is(err, ErrRPC) {
		return errors.Join(ErrResultShape, err)
	}
	return err
}

// TransportError is a signed MTProto transport status, distinct from RPCError.
// -404 means the DC could not accept the auth-key/packet; -429 is a transport
// flood without a server-specified retry duration. Neither authorizes automatic
// key deletion, session rotation or repeated reconnects.
type TransportError = bootstrap.TransportError

// BadMessageError retains the final service code when protocol retries stop.
type BadMessageError = bootstrap.BadMessageError

// FrameDiag captures bounded, secret-free wire frame metadata for diagnostics.
type FrameDiag = bootstrap.FrameDiag

// ErrReceiveLimit rejects a compressed frame exceeding bounded decoded work.
var ErrReceiveLimit = bootstrap.ErrReceiveLimit

// ErrRPCBackpressure means this new outgoing RPC was not admitted; the stream remains usable.
var ErrRPCBackpressure = bootstrap.ErrRPCBackpressure
