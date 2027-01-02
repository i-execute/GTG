package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

// FileReferenceRefresher returns fresh reference bytes from the caller's known
// source for this particular file. It cannot change the requested location.
type FileReferenceRefresher func(context.Context) ([]byte, error)

const maxRefreshedFileReference = 1 << 20

type downloadReference struct {
	original *tlpack.Object
	fresh    atomic.Pointer[tlpack.Object]
	refresh  FileReferenceRefresher
	mu       sync.Mutex
	done     chan struct{}
	err      error
}

func newDownloadReference(loc *tlpack.Object, refresh FileReferenceRefresher) *downloadReference {
	if refresh == nil || loc.Plan() == nil || loc.Plan().Function || loc.Plan().Result != "InputFileLocation" {
		return nil
	}
	field, ok := loc.Field("file_reference")
	if _, bytesOK := field.Bytes(); !ok || !bytesOK {
		return nil
	}
	return &downloadReference{original: loc.Copy(), refresh: refresh}
}

func (r *downloadReference) renew(ctx context.Context) (*tlpack.Object, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	if done := r.done; done != nil {
		r.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-done:
			return r.fresh.Load(), r.err
		}
	}
	r.done = make(chan struct{})
	r.mu.Unlock()

	ref, err := r.refresh(ctx)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil {
		old, _ := r.original.Field("file_reference")
		oldRef, _ := old.Bytes()
		if len(ref) == 0 || len(ref) > maxRefreshedFileReference || bytes.Equal(ref, oldRef) {
			err = fmt.Errorf("%w: unusable replacement file reference", ErrTransfer)
		} else {
			next := r.original.Copy()
			next.Set("file_reference", tlpack.VBytes(ref))
			r.fresh.Store(next)
		}
	}
	r.err = err
	close(r.done)
	return r.fresh.Load(), err
}

func (r *downloadReference) getFile(ctx context.Context, lane *Managed, loc *tlpack.Object, off int64, limit int32, cdn bool) (*ObjectResult, error) {
	if r != nil {
		loc = r.fresh.Load()
		if loc == nil {
			loc = r.original
		}
	}
	call := func(loc *tlpack.Object) (*ObjectResult, error) {
		req, err := views.UploadGetFileWithOptions(lane.ActiveRegistry(), loc, off, limit, views.GetFileOptions{Precise: true, CDNSupported: cdn})
		if err != nil {
			return nil, err
		}
		return lane.CallObject(ctx, req)
	}
	res, err := call(loc)
	if r == nil || err == nil || loc != r.original {
		return res, err
	}
	var rpc *RPCError
	if !errors.As(err, &rpc) || rpc.Code != 400 || (rpc.Message != "FILE_REFERENCE_EXPIRED" && rpc.Message != "FILE_REFERENCE_INVALID") {
		return res, err
	}
	next, renewErr := r.renew(ctx)
	if renewErr != nil {
		return nil, errors.Join(err, renewErr)
	}
	return call(next)
}
