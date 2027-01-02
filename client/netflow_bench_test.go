package client

import (
	"context"
	"crypto/rand"
	"sync"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
)

func netflowServer(b *testing.B) *bootstrap.FakeServer {
	b.Helper()
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index + 1)
	}
	var salt [8]byte
	salt[0] = 5
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true, AuthKey: key, Salt: salt})
	if err != nil {
		b.Fatal(err)
	}
	server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
		return bootstrap.FakeDefaultResult(request.Name)
	})
	b.Cleanup(func() { _ = server.Close() })
	return server
}

func netflowHandshake(b *testing.B, server *bootstrap.FakeServer) bootstrap.AuthResult {
	b.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	public, _ := server.PublicKey()
	result, err := bootstrap.CreateAuthKeyWithKeys(ctx, server.Addr(), bootstrap.Intermediate, false, 1, []core.RSAPublicKey{public}, rand.Reader)
	if err != nil {
		b.Fatalf("handshake: %v", err)
	}
	return result
}

func netflowCall(ctx context.Context, managed *Managed) error {
	_, err := managed.Call(ctx, tl.Dynamic{Name: "help.getConfig", Fields: map[string]any{}})
	return err
}

func BenchmarkNetFreshFirstRPC(b *testing.B) {
	server := netflowServer(b)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		result := netflowHandshake(b, server)
		managed, err := NewManaged(configFromAuth(result), func(ctx context.Context, value Config) (RPCSession, error) {
			return Dial(ctx, value)
		}, nil, RetryPolicy{MaxAttempts: 3, Backoff: 20 * time.Millisecond, MaxFloodWait: 3 * time.Second})
		if err != nil {
			b.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err = netflowCall(ctx, managed)
		cancel()
		if err != nil {
			b.Fatal(err)
		}
		_ = managed.Close()
		result.Close()
	}
}

func BenchmarkNetEstablishedRPC(b *testing.B) {
	server := netflowServer(b)
	result := netflowHandshake(b, server)
	defer result.Close()
	managed, err := NewManaged(configFromAuth(result), func(ctx context.Context, value Config) (RPCSession, error) {
		return Dial(ctx, value)
	}, nil, RetryPolicy{MaxAttempts: 3, Backoff: 20 * time.Millisecond, MaxFloodWait: 3 * time.Second})
	if err != nil {
		b.Fatal(err)
	}
	defer managed.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := netflowCall(ctx, managed); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if err := netflowCall(ctx, managed); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNetEstablishedInFlight8(b *testing.B) {
	netflowInFlight(b, 8, 0)
}

func BenchmarkNetEstablishedInFlight32(b *testing.B) {
	netflowInFlight(b, 32, 0)
}

func BenchmarkNetStreamInFlight8(b *testing.B) {
	netflowInFlight(b, 8, 128)
}

func BenchmarkNetStreamInFlight32(b *testing.B) {
	netflowInFlight(b, 32, 128)
}

func netflowInFlight(b *testing.B, workers int, updateBuffer int) {
	server := netflowServer(b)
	result := netflowHandshake(b, server)
	defer result.Close()
	config := configFromAuth(result)
	config.UpdateBuffer = updateBuffer
	managed, err := NewManaged(config, func(ctx context.Context, value Config) (RPCSession, error) {
		return Dial(ctx, value)
	}, nil, RetryPolicy{MaxAttempts: 3, Backoff: 20 * time.Millisecond, MaxFloodWait: 3 * time.Second})
	if err != nil {
		b.Fatal(err)
	}
	defer managed.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := netflowCall(ctx, managed); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		b.StopTimer()
		var group sync.WaitGroup
		failures := make(chan error, workers)
		b.StartTimer()
		for worker := 0; worker < workers; worker++ {
			group.Add(1)
			go func() {
				defer group.Done()
				if err := netflowCall(ctx, managed); err != nil {
					failures <- err
				}
			}()
		}
		group.Wait()
		select {
		case err := <-failures:
			b.Fatal(err)
		default:
		}
	}
}

func BenchmarkNetReconnectFirstRPC(b *testing.B) {
	server := netflowServer(b)
	result := netflowHandshake(b, server)
	defer result.Close()
	managed, err := NewManaged(configFromAuth(result), func(ctx context.Context, value Config) (RPCSession, error) {
		return Dial(ctx, value)
	}, nil, RetryPolicy{MaxAttempts: 5, Backoff: 10 * time.Millisecond, MaxFloodWait: 3 * time.Second})
	if err != nil {
		b.Fatal(err)
	}
	defer managed.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := netflowCall(ctx, managed); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		b.StopTimer()
		server.DropClients()
		b.StartTimer()
		if err := netflowCall(ctx, managed); err != nil {
			b.Fatal(err)
		}
	}
}
