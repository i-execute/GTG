package client

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/i-execute/GTG/views"
)

func TurboUploadStream(ctx context.Context, primary *Managed, name string, source io.Reader, opts TransferOptions) (*UploadResult, error) {
	if ctx == nil || primary == nil || name == "" || source == nil {
		return nil, ErrTransfer
	}
	ctx, finish, err := operationContext(ctx, primary.lifetime)
	if err != nil {
		return nil, err
	}
	defer finish()
	opts.ConnectionsPerDC, opts.InFlightPerConnection = 1, 1
	opts, err = opts.normalized(true)
	if err != nil {
		return nil, err
	}
	var raw [8]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return nil, err
	}
	id := int64(binary.LittleEndian.Uint64(raw[:]))
	pool, _, err := openLanePool(ctx, primary, opts.TargetDC, opts)
	if err != nil {
		return nil, err
	}
	defer pool.close()
	lane := pool.lanes[0]
	buf := make([]byte, opts.PartSize)
	defer clear(buf)
	digest := sha256.New()
	var size int64
	var parts int32
	for {
		n, re := readTransferChunk(ctx, source, buf)
		eof := errors.Is(re, io.EOF)
		if re != nil && !eof {
			return nil, fmt.Errorf("%w: stream part %d: %w", ErrTransfer, parts, re)
		}
		if n == 0 && parts == 0 {
			return nil, fmt.Errorf("%w: empty stream", ErrTransfer)
		}
		if n > 0 && int(parts) >= opts.MaxParts {
			return nil, fmt.Errorf("%w: stream exceeds maximum parts", ErrTransfer)
		}
		if n > 0 && int(parts)+1 == opts.MaxParts && !eof {
			var extra [1]byte
			more, tailErr := readTransferChunk(ctx, source, extra[:])
			if tailErr != nil && !errors.Is(tailErr, io.EOF) {
				return nil, fmt.Errorf("%w: stream tail: %w", ErrTransfer, tailErr)
			}
			if more != 0 {
				return nil, fmt.Errorf("%w: stream exceeds maximum parts", ErrTransfer)
			}
			eof = true
		}
		total := int32(-1)
		if eof {
			total = parts
			if n > 0 {
				total++
			}
		}
		request, err := views.UploadSaveBigFilePart(lane.ActiveRegistry(), id, parts, total, buf[:n])
		if err != nil {
			return nil, err
		}
		ack, err := lane.CallObject(ctx, request)
		if err != nil {
			return nil, err
		}
		if obj := ack.Object(); obj == nil || obj.Plan() == nil || obj.Plan().Name != "boolTrue" {
			return nil, fmt.Errorf("%w: stream part %d not acknowledged", ErrTransfer, parts)
		}
		if n > 0 {
			parts++
			size += int64(n)
			_, _ = digest.Write(buf[:n])
			if opts.OnProgress != nil {
				opts.OnProgress(size, -1)
			}
		}
		if eof {
			break
		}
	}
	file, err := views.InputFileBig(primary.ActiveRegistry(), id, parts, name)
	if err != nil {
		return nil, err
	}
	result := &UploadResult{FileID: id, Parts: parts, Size: size, Big: true, InputFile: file}
	copy(result.SHA256[:], digest.Sum(nil))
	return result, nil
}
