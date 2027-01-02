package client

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"net"
	"net/netip"
	"strconv"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

type cdnNegotiator func(context.Context, string, Transport, bool, int32, []core.RSAPublicKey) (AuthKeyResult, error)

// CDNResolverFromOrigin enables direct TCP CDN transfers using only endpoint
// options and public keys supplied by the application's authorized origin.
// Creating the resolver performs no network I/O. It does not negotiate proxy,
// obfuscated-only or WebSocket routes; those require a custom resolver.
func CDNResolverFromOrigin(origin *Managed, transport Transport) DCResolver {
	return newCDNOriginResolver(origin, transport, negotiateCDNTCP)
}

func negotiateCDNTCP(ctx context.Context, ep string, t Transport, test bool, dc int32, keys []core.RSAPublicKey) (AuthKeyResult, error) {
	raw, err := bootstrap.CreateAuthKeyWithKeys(ctx, ep, bootstrap.Transport(t), test, dc, keys, rand.Reader)
	if err != nil {
		return AuthKeyResult{}, err
	}
	defer raw.Close()
	return AuthKeyResult{AuthKey: raw.AuthKey, ServerSalt: raw.ServerSalt, TimeOffset: raw.TimeOffset, Endpoint: ep, Transport: t, DC: int(dc)}, nil
}

func newCDNOriginResolver(origin *Managed, transport Transport, negotiate cdnNegotiator) DCResolver {
	return func(ctx context.Context, source Config, dc int) (Config, error) {
		if origin == nil || ctx == nil || negotiate == nil || dc <= 0 || dc > math.MaxInt32 || transport > PaddedIntermediate {
			return Config{}, ErrParam
		}
		if err := ctx.Err(); err != nil {
			return Config{}, err
		}
		origin.configMu.RLock()
		originID := origin.config.APIID
		originRestricted := origin.config.Proxy != nil || origin.config.WS != nil || origin.config.cdnOnly || origin.config.mediaOnly
		origin.configMu.RUnlock()
		if originRestricted || source.Proxy != nil || source.WS != nil {
			return Config{}, fmt.Errorf("%w: CDN route needs a transport-specific resolver", ErrTransfer)
		}
		apiID := source.APIID
		if apiID == 0 {
			apiID = originID
		}
		if apiID <= 0 || apiID > math.MaxInt32 {
			return Config{}, ErrParam
		}
		cfg, err := origin.GetConfig(ctx)
		if err != nil {
			return Config{}, fmt.Errorf("%w: read origin DC options: %w", ErrTransfer, err)
		}
		endpoint, err := cdnConfigEndpoint(cfg, int32(dc))
		if err != nil {
			return Config{}, err
		}
		keysResult, err := origin.InvokeAny(ctx, "help.getCdnConfig", nil)
		if err != nil {
			return Config{}, fmt.Errorf("%w: read origin CDN trust configuration: %w", ErrTransfer, err)
		}
		keys, err := cdnKeysForDC(keysResult.Object(), int32(dc))
		if err != nil {
			return Config{}, err
		}
		if err = ctx.Err(); err != nil {
			return Config{}, err
		}
		fresh, err := negotiate(ctx, endpoint, transport, cfg.TestMode(), int32(dc), keys)
		if err != nil {
			fresh.Clear()
			return Config{}, fmt.Errorf("%w: negotiate CDN connection: %w", ErrTransfer, err)
		}
		if err = ctx.Err(); err != nil {
			fresh.Clear()
			return Config{}, err
		}
		if len(fresh.AuthKey) != 256 {
			fresh.Clear()
			return Config{}, fmt.Errorf("%w: invalid anonymous CDN session", ErrTransfer)
		}
		return Config{Endpoint: endpoint, DC: dc, Transport: transport, AuthKey: fresh.AuthKey, ServerSalt: fresh.ServerSalt, TimeOffset: fresh.TimeOffset, APIID: apiID, UpdateBuffer: source.UpdateBuffer, cdnOnly: true, skipSchemaRefresh: true}, nil
	}
}

func cdnConfigEndpoint(config views.Config, dc int32) (string, error) {
	return directFileEndpoint(config, dc, true)
}

func directFileEndpoint(config views.Config, dc int32, cdn bool) (string, error) {
	for _, d := range config.DCOptions() {
		id, ok := d.ID()
		if !ok || id != dc || d.IsCDN() != cdn || (!cdn && !d.IsMediaOnly()) || d.IsTCPOOnly() {
			continue
		}
		if secret, ok := d.Object().Field("secret"); ok {
			if raw, set := secret.Bytes(); set && len(raw) > 0 {
				continue
			}
		}
		ipString, ok := d.IPAddress()
		port, okPort := d.Port()
		if !ok || !okPort || port <= 0 || port > 65535 {
			continue
		}
		ip, err := netip.ParseAddr(ipString)
		if err != nil || ip.Zone() != "" || ip.Is4In6() || ip.Is6() != d.IsIPv6() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
			continue
		}
		return net.JoinHostPort(ip.String(), strconv.Itoa(int(port))), nil
	}
	role := "media-only"
	if cdn {
		role = "CDN"
	}
	return "", fmt.Errorf("%w: origin advertised no usable direct %s route for DC %d", ErrTransfer, role, dc)
}

func cdnKeysForDC(obj *tlpack.Object, dc int32) ([]core.RSAPublicKey, error) {
	if obj == nil || obj.Plan() == nil || obj.Plan().Name != "cdnConfig" {
		return nil, ErrTransfer
	}
	field, _ := obj.Field("public_keys")
	list, ok := field.List()
	if !ok {
		return nil, ErrTransfer
	}
	var keys []core.RSAPublicKey
	for _, v := range list {
		entry, ok := v.Object()
		if !ok || entry == nil || entry.Plan() == nil || entry.Plan().Name != "cdnPublicKey" {
			continue
		}
		f, _ := entry.Field("dc_id")
		id, ok := f.Int32()
		if !ok || id != dc {
			continue
		}
		f, _ = entry.Field("public_key")
		s, ok := f.String()
		if !ok || len(s) > 8192 {
			continue
		}
		key, err := bootstrap.ParseServerPublicKey([]byte(s))
		if err != nil {
			continue
		}
		keys = append(keys, key)
		if len(keys) == 32 {
			break
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("%w: origin supplied no valid CDN public key for DC %d", ErrTransfer, dc)
	}
	return keys, nil
}
