package turbo

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"
)

type replayDial struct {
	attempts     []int32
	stores       map[int32]map[int32][]byte
	routes       map[int32]int32
	redirectPart int32
}

func (d *replayDial) DialFileDC(ctx context.Context, dc int32) (FileClient, error) {
	d.attempts = append(d.attempts, dc)
	if len(d.attempts) > 8 {
		return nil, ErrLanes
	}
	if d.stores[dc] == nil {
		d.stores[dc] = make(map[int32][]byte)
	}
	return &replayLane{dial: d, dc: dc}, nil
}

type replayLane struct {
	dial *replayDial
	dc   int32
}

func (l *replayLane) Close() error { return nil }
func (l *replayLane) redirect(p int32) error {
	if next, ok := l.dial.routes[l.dc]; ok && p == l.dial.redirectPart {
		return MigrateError{DC: next}
	}
	return nil
}
func (l *replayLane) SavePart(ctx context.Context, id int64, part int32, data []byte) error {
	if err := l.redirect(part); err != nil {
		return err
	}
	l.dial.stores[l.dc][part] = bytes.Clone(data)
	return nil
}
func (l *replayLane) ReadPart(ctx context.Context, ref []byte, offset int64, limit int32) ([]byte, error) {
	p := int32(offset / 4096)
	if err := l.redirect(p); err != nil {
		return nil, err
	}
	return bytes.Repeat([]byte{byte(l.dc)}, int(limit)), nil
}

func TestMigrationReplaysAllPartsOnFinalDC(t *testing.T) {
	for _, upload := range []bool{false, true} {
		label := "download"
		if upload {
			label = "upload"
		}
		t.Run(label, func(t *testing.T) {
			d := &replayDial{stores: map[int32]map[int32][]byte{}, routes: map[int32]int32{2: 4}, redirectPart: 1}
			data := payload(4096*2 + 10)
			var seen []int64
			opt := Options{PartSize: 4096, Lanes: 1, Progress: func(n, total int64) {
				seen = append(seen, n)
				if total != int64(len(data)) {
					t.Errorf("total %d", total)
				}
			}}
			if upload {
				got, err := Upload(t.Context(), d, UploadTarget{DC: 2, FileID: 7, Data: data}, opt)
				if err != nil {
					t.Fatal(err)
				}
				var joined []byte
				for i := int32(0); i < got.Parts; i++ {
					joined = append(joined, d.stores[4][i]...)
				}
				if !bytes.Equal(joined, data) {
					t.Errorf("final DC owns %d of %d bytes", len(joined), len(data))
				}
			} else {
				got, _, err := Download(t.Context(), d, DownloadTarget{DC: 2, Ref: []byte{7}, Size: int64(len(data))}, opt)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, bytes.Repeat([]byte{4}, len(data))) {
					t.Error("contains data from the old route")
				}
			}
			if !reflect.DeepEqual(seen, []int64{4096, 8192, int64(len(data))}) {
				t.Errorf("progress %v", seen)
			}
		})
	}
}

func TestMigrationRejectsInvalidOrRepeatedDC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		routes map[int32]int32
		want   []int32
	}{{"same", map[int32]int32{2: 2}, []int32{2}}, {"cycle", map[int32]int32{2: 4, 4: 2}, []int32{2, 4}}, {"invalid", map[int32]int32{2: -4}, []int32{2}}} {
		t.Run(tc.name, func(t *testing.T) {
			d := &replayDial{stores: map[int32]map[int32][]byte{}, routes: tc.routes}
			_, err := Upload(t.Context(), d, UploadTarget{DC: 2, FileID: 4, Data: payload(4096)}, Options{PartSize: 4096, Lanes: 1})
			var migrate MigrateError
			if !errors.As(err, &migrate) || !reflect.DeepEqual(d.attempts, tc.want) {
				t.Fatalf("routes %v, error %v", d.attempts, err)
			}
		})
	}
}
