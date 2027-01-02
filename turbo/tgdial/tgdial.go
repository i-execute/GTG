package tgdial

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"github.com/i-execute/GTG/internal/filelimits"
	"github.com/i-execute/GTG/internal/mask"
	"maps"
	"math"
	"math/bits"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/turbo"
	"github.com/i-execute/GTG/views"
)

type Options struct {
	TestDC      bool
	BigFile     bool
	TotalPart   int32
	SourceDC    int32
	FallbackKey []byte
	SourceSalt  [8]byte
	SourceTime  int64
	BotToken    string
}

type keyFactory func(context.Context, string, client.Transport, bool, int) (client.AuthKeyResult, error)
type Dialer struct {
	discoveredDC atomic.Int32
	negotiate    keyFactory
	source       *client.Client
	apiID        int
	apiHash      []byte
	endpoints    map[int32]string
	options      Options
	life         context.Context
	stop         context.CancelFunc
	bridges      bridgePool
}

func New(source *client.Client, apiID int, apiHash []byte, endpoints map[int32]string, options Options) *Dialer {
	options.FallbackKey = bytes.Clone(options.FallbackKey)
	life, stop := context.WithCancel(context.Background())
	return &Dialer{negotiate: client.CreateAuthKey, life: life, stop: stop, source: source, apiID: apiID, apiHash: bytes.Clone(apiHash), endpoints: maps.Clone(endpoints), options: options}
}

func callObj(ctx context.Context, cli *client.Client, name string, fields map[string]tlpack.Value) (*tlpack.Object, error) {
	res, err := cli.InvokeObject(ctx, name, fields)
	if err != nil {
		return nil, err
	}
	obj := res.Object()
	if obj == nil {
		return nil, client.ErrRPC
	}
	return obj, nil
}

func defaultRegistry() *tlpack.Registry {
	if reg := tlpack.Current(); reg != nil {
		return reg
	}
	return schema.BuiltinRegistry()
}

func (d *Dialer) ResolveFileDC(ctx context.Context) (int32, error) {
	if d == nil || d.source == nil || ctx == nil {
		return 0, turbo.ErrLanes
	}
	ctx, finish, err := d.operation(ctx)
	if err != nil {
		return 0, err
	}
	defer finish()
	var probe [8]byte
	if _, err := rand.Read(probe[:]); err != nil {
		return 0, err
	}
	fileID := int64(binary.BigEndian.Uint64(probe[:]) & math.MaxInt64)
	lane := fileClient{connection: d.source}
	err = lane.SavePart(ctx, fileID, 0, []byte{0})
	if err == nil {
		return d.sourceDC(ctx)
	}
	var migration turbo.MigrateError
	if errors.As(err, &migration) {
		return migration.DC, nil
	}
	return 0, err
}

func (d *Dialer) sourceDC(ctx context.Context) (int32, error) {
	if d.options.SourceDC < 0 {
		return 0, turbo.ErrLanes
	}
	if d.options.SourceDC > 0 {
		return d.options.SourceDC, nil
	}
	if dc := d.discoveredDC.Load(); dc > 0 {
		return dc, nil
	}
	obj, e := callObj(ctx, d.source, mask.HelpGetNearestDc.String(), nil)
	if e != nil {
		return 0, e
	}
	field, ok := obj.Field("this_dc")
	dc, valid := field.Int32()
	if !ok || !valid || dc <= 0 {
		return 0, client.ErrResultShape
	}
	d.discoveredDC.Store(dc)
	return dc, nil
}

func (d *Dialer) exportFor(ctx context.Context, source *client.Client, dc int32) (int64, []byte, error) {
	exported, err := callObj(ctx, source, mask.AuthExportAuthorization.String(), map[string]tlpack.Value{"dc_id": tlpack.VInt32(dc)})
	if err != nil {
		return 0, nil, err
	}
	if exported.Plan() == nil || exported.Plan().Name != mask.AuthExportedAuthorization.String() {
		return 0, nil, client.ErrResultShape
	}
	exportIDValue, _ := exported.Field("id")
	exportID, ok := exportIDValue.Int64()
	if !ok {
		raw, valid := exportIDValue.Int32()
		if !valid {
			return 0, nil, client.ErrResultShape
		}
		exportID = int64(raw)
	}
	exportBytesValue, _ := exported.Field("bytes")
	exportBytes, ok := exportBytesValue.Bytes()
	if !ok || len(exportBytes) == 0 {
		return 0, nil, client.ErrResultShape
	}
	return exportID, exportBytes, nil
}

func confirmLaneAuthorization(ctx context.Context, conn *client.Client, name string, fields map[string]tlpack.Value) error {
	obj, err := callObj(ctx, conn, name, fields)
	if err != nil {
		return err
	}
	auth, ok := views.AuthorizationOf(obj)
	if !ok || auth.Kind() != "auth.authorization" {
		return client.ErrResultShape
	}
	return nil
}
func (d *Dialer) configFor(dc int32, endpoint string, authKey []byte, salt [8]byte, offset int64) client.Config {
	return client.Config{
		Endpoint:      endpoint,
		Transport:     client.Intermediate,
		AuthKey:       authKey,
		ServerSalt:    salt,
		TimeOffset:    offset,
		APIID:         d.apiID,
		APIHash:       d.apiHash,
		DeviceModel:   "GTG",
		SystemVersion: "Go",
		AppVersion:    "0.2-next",
		Language:      "en",
		DC:            int(dc),
	}
}

func (d *Dialer) openBridge(ctx context.Context, home int32) (*bridgeSession, error) {
	endpoint, ok := d.endpoints[home]
	if !ok {
		return nil, turbo.ErrLanes
	}
	keyResult, err := d.negotiate(ctx, endpoint, client.Intermediate, d.options.TestDC, int(home))
	if err != nil {
		return nil, err
	}
	defer keyResult.Clear()
	config := d.configFor(home, endpoint, keyResult.AuthKey, keyResult.ServerSalt, keyResult.TimeOffset)
	connection, err := client.Dial(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := connection.InheritSchema(ctx, d.source); err != nil {
		_ = connection.Close()
		return nil, err
	}
	err = confirmLaneAuthorization(ctx, connection, mask.AuthImportBotAuthorization.String(), map[string]tlpack.Value{
		"flags":          tlpack.VInt32(0),
		"api_id":         tlpack.VInt32(int32(d.apiID)),
		"api_hash":       tlpack.VString(string(d.apiHash)),
		"bot_auth_token": tlpack.VString(d.options.BotToken),
	})
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	return &bridgeSession{client: connection, key: bytes.Clone(keyResult.AuthKey), salt: keyResult.ServerSalt, offset: keyResult.TimeOffset}, nil
}

func (d *Dialer) DialFileDC(ctx context.Context, dc int32) (turbo.FileClient, error) {
	ctx, finish, err := d.operation(ctx)
	if err != nil {
		return nil, err
	}
	defer finish()
	if d.source == nil || dc <= 0 {
		return nil, turbo.ErrLanes
	}

	endpoint, ok := d.endpoints[dc]
	if !ok {
		return nil, turbo.ErrLanes
	}
	exportID, exportBytes, err := d.exportFor(ctx, d.source, dc)
	if err != nil {
		var rpcErr *client.RPCError
		if !errors.As(err, &rpcErr) {
			return nil, err
		}
		switch {
		case rpcErr.Code == 303 && rpcErr.MigrateDC > 0 && int64(rpcErr.MigrateDC) <= math.MaxInt32 && d.options.BotToken != "" && (strings.HasPrefix(rpcErr.Message, "USER_MIGRATE_") || strings.HasPrefix(rpcErr.Message, "NETWORK_MIGRATE_") || strings.HasPrefix(rpcErr.Message, "BOT_MIGRATE_")):
			home := int32(rpcErr.MigrateDC)
			bridge, openErr := d.bridgeFor(ctx, home, d.openBridge)
			if openErr != nil {
				return nil, openErr
			}
			if dc == home {
				return d.openLane(ctx, dc, endpoint, bridge.key, bridge.salt, bridge.offset, 0, nil)
			}
			if err := bridge.client.InheritSchema(ctx, d.source); err != nil {
				return nil, err
			}
			exportID, exportBytes, err = d.exportFor(ctx, bridge.client, dc)
			if err != nil {
				return nil, err
			}
		case rpcErr.Code == 400 && rpcErr.Message == "DC_ID_INVALID":
			if len(d.options.FallbackKey) != 256 {
				return nil, err
			}
			sourceDC, checkErr := d.sourceDC(ctx)
			if checkErr != nil {
				return nil, errors.Join(err, checkErr)
			}
			if dc != sourceDC {
				return nil, err
			}
			return d.openLane(ctx, dc, endpoint, d.options.FallbackKey, d.options.SourceSalt, d.options.SourceTime, 0, nil)
		default:
			return nil, err
		}
	}
	keyResult, err := d.negotiate(ctx, endpoint, client.Intermediate, d.options.TestDC, int(dc))
	if err != nil {
		return nil, err
	}
	defer keyResult.Clear()
	return d.openLane(ctx, dc, endpoint, keyResult.AuthKey, keyResult.ServerSalt, keyResult.TimeOffset, exportID, exportBytes)
}

func (d *Dialer) openLane(ctx context.Context, dc int32, endpoint string, authKey []byte, salt [8]byte, offset int64, exportID int64, exportBytes []byte) (turbo.FileClient, error) {
	config := d.configFor(dc, endpoint, authKey, salt, offset)
	connection, err := client.Dial(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := connection.InheritSchema(ctx, d.source); err != nil {
		_ = connection.Close()
		return nil, err
	}
	if exportBytes != nil {
		err = confirmLaneAuthorization(ctx, connection, mask.AuthImportAuthorization.String(), map[string]tlpack.Value{
			"id":    tlpack.VInt64(exportID),
			"bytes": tlpack.VBytes(exportBytes),
		})
		if err != nil {
			_ = connection.Close()
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		_ = connection.Close()
		return nil, err
	}
	return &fileClient{connection: connection, options: d.options}, nil
}

type fileClient struct {
	connection *client.Client
	options    Options
}

func fileTransferError(err error) error {
	var rpc *client.RPCError
	if !errors.As(err, &rpc) || rpc == nil {
		return err
	}
	if rpc.Code == 420 && rpc.FloodWait > 0 {
		seconds := int64(rpc.FloodWait)
		wait := time.Duration(math.MaxInt64)
		if seconds <= math.MaxInt64/int64(time.Second) {
			wait = time.Duration(seconds) * time.Second
		}
		return errors.Join(err, turbo.FloodError{Wait: wait})
	}
	if rpc.Code == 303 && rpc.MigrateDC > 0 && int64(rpc.MigrateDC) <= math.MaxInt32 && strings.HasPrefix(rpc.Message, "FILE_MIGRATE_") {
		return errors.Join(err, turbo.MigrateError{DC: int32(rpc.MigrateDC)})
	}
	if rpc.Code == 303 || rpc.Code == 401 || rpc.Code == 403 || rpc.Code == 406 && rpc.Message == "FILEREF_UPGRADE_NEEDED" {
		return errors.Join(err, turbo.ErrRetryNeedsChange)
	}
	if rpc.Code == 400 {
		switch rpc.Message {
		case "FILE_PART_EMPTY", "FILE_PART_INVALID", "FILE_PART_SIZE_INVALID", "FILE_PARTS_INVALID", "CDN_METHOD_INVALID", "CHANNEL_INVALID", "CHANNEL_PRIVATE", "FILE_ID_INVALID", "FILE_REFERENCE_EMPTY", "FILE_REFERENCE_EXPIRED", "FILE_REFERENCE_INVALID", "LIMIT_INVALID", "LOCATION_INVALID", "MSG_ID_INVALID", "OFFSET_INVALID", "PEER_ID_INVALID":
			return errors.Join(err, turbo.ErrRetryNeedsChange)
		}
	}
	return err
}

func (c *fileClient) SavePart(ctx context.Context, fileID int64, part int32, data []byte) error {
	return c.save(ctx, fileID, part, c.options.TotalPart, c.options.BigFile, data)
}

func (c *fileClient) SaveSizedPart(ctx context.Context, p turbo.UploadPart) error {
	if p.FileSize <= 0 || p.TotalParts <= 0 || p.Index < 0 || p.Index >= p.TotalParts || len(p.Data) == 0 || len(p.Data) > 512<<10 || int64(len(p.Data)) > p.FileSize {
		return turbo.ErrPart
	}
	return c.save(ctx, p.FileID, p.Index, p.TotalParts, p.FileSize > 10<<20, p.Data)
}

func (c *fileClient) save(ctx context.Context, fileID int64, part, total int32, big bool, data []byte) error {
	fields := map[string]tlpack.Value{
		"file_id":   tlpack.VInt64(fileID),
		"file_part": tlpack.VInt32(part),
		"bytes":     tlpack.VBytes(data),
	}
	name := mask.UploadSaveFilePart.String()
	if big {
		name = mask.UploadSaveBigFilePart.String()
		fields["file_total_parts"] = tlpack.VInt32(total)
	}
	result, err := callObj(ctx, c.connection, name, fields)
	if err != nil {
		return fileTransferError(err)
	}
	if result.Plan() == nil || result.Plan().Name != "boolTrue" {
		return turbo.ErrPart
	}
	return nil
}

func (c *fileClient) ReadPart(ctx context.Context, ref []byte, offset int64, limit int32) ([]byte, error) {
	const page int64 = 1 << 20
	if offset < 0 || limit <= 0 || int64(limit) > page || offset > math.MaxInt64-int64(limit) {
		return nil, turbo.ErrPart
	}
	reg := c.connection.ActiveRegistry()
	if reg == nil {
		reg = defaultRegistry()
	}
	location, unknown, err := tlpack.DecodeWith(reg, ref, tlpack.DefaultLimits())
	if err != nil {
		return nil, err
	}
	if unknown != nil || location.Plan() == nil || location.Plan().Function || location.Plan().Result != "InputFileLocation" {
		return nil, turbo.ErrPart
	}
	var out []byte
	for len(out) < int(limit) {
		current := offset + int64(len(out))
		base := current - current%4096
		skip := int(current - base)
		remaining := int(limit) - len(out)
		room := int(page - base%page)
		wanted := max(4096, skip+remaining)
		wire := min(filelimits.NativeDownloadPayload, 1<<bits.Len(uint(wanted-1)), 1<<(bits.Len(uint(room))-1))
		result, callErr := callObj(ctx, c.connection, mask.UploadGetFile.String(), map[string]tlpack.Value{
			"location": tlpack.VObject(location), "offset": tlpack.VInt64(base), "limit": tlpack.VInt32(int32(wire)),
		})
		if callErr != nil {
			return nil, fileTransferError(callErr)
		}
		raw, _ := result.Field("bytes")
		data, ok := raw.Bytes()
		if !ok || len(data) > wire {
			return nil, turbo.ErrPart
		}
		if len(data) <= skip {
			break
		}
		n := min(len(data)-skip, remaining)
		if len(out) == 0 && (n == remaining || len(data) < wire) {
			return data[skip : skip+n : skip+n], nil
		}
		if out == nil {
			out = make([]byte, 0, limit)
		}
		out = append(out, data[skip:skip+n]...)
		if len(data) < wire {
			break
		}
	}
	return out, nil
}

func (c *fileClient) Close() error {
	return c.connection.Close()
}

func DocumentRef(id, accessHash int64, fileReference []byte) ([]byte, error) {
	return DocumentRefWithRegistry(defaultRegistry(), id, accessHash, fileReference)
}

func DocumentRefWithRegistry(reg *tlpack.Registry, id, accessHash int64, fileReference []byte) ([]byte, error) {
	if reg == nil {
		return nil, turbo.ErrPart
	}
	loc, err := reg.Build("inputDocumentFileLocation", map[string]tlpack.Value{
		"id": tlpack.VInt64(id), "access_hash": tlpack.VInt64(accessHash), "file_reference": tlpack.VBytes(fileReference), "thumb_size": tlpack.VString(""),
	})
	if err != nil {
		return nil, err
	}
	if plan := loc.Plan(); plan.Function || plan.Result != "InputFileLocation" {
		return nil, turbo.ErrPart
	}
	return tlpack.Encode(loc)
}

func UploadedFileFields(fileID int64, partCount int32, name, mime string, big bool) tl.Dynamic {
	file := tl.Dynamic{Name: "inputFile", Fields: map[string]any{
		"id":           fileID,
		"parts":        partCount,
		"name":         name,
		"md5_checksum": "",
	}}
	if big {
		file = tl.Dynamic{Name: "inputFileBig", Fields: map[string]any{
			"id":    fileID,
			"parts": partCount,
			"name":  name,
		}}
	}
	return tl.Dynamic{Name: "inputMediaUploadedDocument", Fields: map[string]any{
		"flags":     int32(0),
		"file":      file,
		"mime_type": mime,
		"attributes": []any{tl.Dynamic{Name: "documentAttributeFilename", Fields: map[string]any{
			"file_name": name,
		}}},
	}}
}

func MediaObject(value tl.Dynamic) (*tlpack.Object, error) {
	return MediaObjectWithRegistry(defaultRegistry(), value)
}

func MediaObjectWithRegistry(reg *tlpack.Registry, value tl.Dynamic) (*tlpack.Object, error) {
	return tlpack.FromDynamic(reg, value)
}

func Endpoint(address string, port uint16) string {
	return net.JoinHostPort(address, strconv.Itoa(int(port)))
}
