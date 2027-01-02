package client

import (
	"context"
	"math"

	"github.com/i-execute/GTG/internal/mask"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func cdnInitQuery(s *SchemaSnapshot, apiID int, req *tlpack.Object) (*tlpack.Object, error) {
	if apiID <= 0 || apiID > math.MaxInt32 || req.Plan().Name != mask.UploadGetCdnFile.String() {
		return nil, ErrParam
	}
	conn, err := views.InitConnection(s.Registry, int32(apiID), "n/a", "n/a", "n/a", "en", req)
	if err != nil {
		return nil, err
	}
	return views.InvokeWithLayer(s.Registry, int32(s.Layer), conn)
}

func (x *Client) callFileLaneObject(ctx context.Context, req *tlpack.Object) (*ObjectResult, error) {
	if x.cdnOnly {
		if req.Plan().Name != mask.UploadGetCdnFile.String() {
			return nil, ErrParam
		}
	} else {
		switch req.Plan().Name {
		case mask.UploadGetFile.String(), mask.UploadSaveFilePart.String(), mask.UploadSaveBigFilePart.String(), mask.UploadGetCdnFileHashes.String(), mask.UploadReuploadCdnFile.String():
		default:
			return nil, ErrParam
		}
	}
	if err := x.mu.RLockContext(ctx); err != nil {
		return nil, err
	}
	if x.session != nil && x.initialized && x.stream != nil {
		defer x.mu.RUnlock()
		res, _, err := x.callObjectLocked(ctx, x.ActiveRegistry(), req)
		return res, err
	}
	x.mu.RUnlock()
	if err := x.mu.LockContext(ctx); err != nil {
		return nil, err
	}
	defer x.mu.Unlock()
	if x.session == nil {
		return nil, ErrRPC
	}
	snap := x.ActiveSnapshot()
	if !x.initialized {
		var err error
		if x.cdnOnly {
			req, err = cdnInitQuery(snap, x.apiID, req)
		} else {
			req, err = x.wrapInitRequest(snap, req)
		}
		if err != nil {
			return nil, err
		}
	}
	res, _, err := x.callObjectLocked(ctx, snap.Registry, req)
	if err == nil {
		x.initialized = true
	}
	return res, err
}
