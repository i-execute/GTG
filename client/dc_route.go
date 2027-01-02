package client

import (
	"bytes"
	"math"
)

func validAccountDC(sourceKey []byte, proxy, websocket bool, target int, dest Config) bool {
	return !dest.mediaOnly && !dest.cdnOnly && validScopedDC(sourceKey, proxy, websocket, target, dest)
}

func validScopedDC(sourceKey []byte, proxy, websocket bool, target int, dest Config) bool {
	if target <= 0 || target > math.MaxInt32 || len(dest.AuthKey) != 256 || bytes.Equal(sourceKey, dest.AuthKey) || dest.Transport > PaddedIntermediate {
		return false
	}
	if dest.DC != 0 && dest.DC != target {
		return false
	}
	if (proxy && dest.Proxy == nil) || (websocket && dest.WS == nil) || (dest.Proxy != nil && dest.WS != nil) || (dest.WS != nil && dest.WS.DC != target) {
		return false
	}
	dest.DC = target
	return hasDialTarget(dest)
}
