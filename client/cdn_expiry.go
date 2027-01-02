package client

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

type expiredCDNToken struct{ cause error }

func (e *expiredCDNToken) Error() string { return e.cause.Error() }
func (e *expiredCDNToken) Unwrap() error { return e.cause }

func cdnTokenError(err error, reupload bool) error {
	var rpc *RPCError
	if errors.As(err, &rpc) && rpc.Code == 400 && (rpc.Message == "FILE_TOKEN_INVALID" || (reupload && rpc.Message == "REQUEST_TOKEN_INVALID")) {
		return &expiredCDNToken{cause: err}
	}
	return err
}

type cdnDestination struct {
	io.WriterAt
	end int64
}

func (w *cdnDestination) WriteAt(p []byte, off int64) (int, error) {
	return w.WriteAtContext(context.Background(), p, off)
}

func (w *cdnDestination) WriteAtContext(ctx context.Context, p []byte, off int64) (int, error) {
	n, err := writeAtContext(ctx, w.WriterAt, p, off)
	if n > 0 {
		w.end = max(w.end, off+int64(n))
	}
	return n, err
}

func downloadRedirected(ctx context.Context, origin *Managed, location *tlpack.Object, redirect views.UploadFile, size int64, dst io.WriterAt, opts TransferOptions, priorEnd int64, ref *downloadReference) (*DownloadResult, error) {
	if opts.CDNResolver == nil {
		return nil, fmt.Errorf("%w: unexpected CDN redirect without advertised CDN support", ErrTransfer)
	}
	sink := &cdnDestination{WriterAt: dst, end: priorEnd}
	result, err := downloadCDN(ctx, origin, redirect, size, sink, opts)
	var expired *expiredCDNToken
	if errors.As(err, &expired) {
		opts.CDNResolver = nil
		opts.UseMediaDC = false
		opts.TargetDC = 0
		result, err = turboDownload(ctx, origin, location, size, dst, opts, ref)
	}
	if err != nil {
		return nil, err
	}
	if result.Size < sink.end {
		return nil, fmt.Errorf("%w: replacement download is shorter than bytes already written", ErrTransfer)
	}
	return result, nil
}
