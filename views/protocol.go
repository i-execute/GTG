package views

import (
	"github.com/i-execute/GTG/internal/mask"
	"github.com/i-execute/GTG/tlpack"
)

// --- Config / DCOption ---

type Config struct{ obj *tlpack.Object }

func ConfigOf(obj *tlpack.Object) (Config, bool) {
	if !nameIs(obj, "config") {
		return Config{}, false
	}
	return Config{obj: obj}, true
}

func (c Config) Object() *tlpack.Object { return c.obj }
func (c Config) ThisDC() (int32, bool)  { return optInt32(c.obj, "this_dc") }
func (c Config) Date() (int32, bool)    { return optInt32(c.obj, "date") }
func (c Config) Expires() (int32, bool) { return optInt32(c.obj, "expires") }
func (c Config) TestMode() bool {
	if obj := optObject(c.obj, "test_mode"); obj != nil {
		return nameIs(obj, "boolTrue")
	}
	return false
}

func (c Config) DCOptions() []DCOption {
	list, ok := optList(c.obj, "dc_options")
	if !ok {
		return nil
	}
	out := make([]DCOption, 0, len(list))
	for _, item := range list {
		if obj, ok := item.Object(); ok {
			if dc, ok := DCOptionOf(obj); ok {
				out = append(out, dc)
			}
		}
	}
	return out
}

type DCOption struct{ obj *tlpack.Object }

func DCOptionOf(obj *tlpack.Object) (DCOption, bool) {
	if !nameIs(obj, "dcOption") {
		return DCOption{}, false
	}
	return DCOption{obj: obj}, true
}

func (d DCOption) Object() *tlpack.Object    { return d.obj }
func (d DCOption) ID() (int32, bool)         { return optInt32(d.obj, "id") }
func (d DCOption) IPAddress() (string, bool) { return optString(d.obj, "ip_address") }
func (d DCOption) Port() (int32, bool)       { return optInt32(d.obj, "port") }
func (d DCOption) IsIPv6() bool              { return optBool(d.obj, "ipv6") }
func (d DCOption) IsMediaOnly() bool         { return optBool(d.obj, "media_only") }
func (d DCOption) IsTCPOOnly() bool          { return optBool(d.obj, "tcpo_only") }
func (d DCOption) IsCDN() bool               { return optBool(d.obj, "cdn") }
func (d DCOption) IsStatic() bool            { return optBool(d.obj, "static") }

// --- Auth / Password / Login views ---

type SentCode struct{ obj *tlpack.Object }

func SentCodeOf(obj *tlpack.Object) (SentCode, bool) {
	if !resultIs(obj, "auth.SentCode") {
		return SentCode{}, false
	}
	return SentCode{obj: obj}, true
}

func (s SentCode) Object() *tlpack.Object { return s.obj }
func (s SentCode) Kind() string {
	if s.obj == nil {
		return ""
	}
	return s.obj.Plan().Name
}
func (s SentCode) PhoneCodeHash() (string, bool) { return optString(s.obj, "phone_code_hash") }
func (s SentCode) Timeout() (int32, bool)        { return optInt32(s.obj, "timeout") }
func (s SentCode) TypeName() string {
	if sub := optObject(s.obj, "type"); sub != nil && sub.Plan() != nil {
		return sub.Plan().Name
	}
	return ""
}

type Authorization struct{ obj *tlpack.Object }

func AuthorizationOf(obj *tlpack.Object) (Authorization, bool) {
	if !resultIs(obj, "auth.Authorization") {
		return Authorization{}, false
	}
	return Authorization{obj: obj}, true
}

func (a Authorization) Object() *tlpack.Object { return a.obj }
func (a Authorization) Kind() string {
	if a.obj == nil {
		return ""
	}
	return a.obj.Plan().Name
}
func (a Authorization) User() (User, bool) { return UserOf(optObject(a.obj, "user")) }

type LoginToken struct{ obj *tlpack.Object }

func LoginTokenOf(obj *tlpack.Object) (LoginToken, bool) {
	if !resultIs(obj, "auth.LoginToken") {
		return LoginToken{}, false
	}
	return LoginToken{obj: obj}, true
}

func (l LoginToken) Object() *tlpack.Object { return l.obj }
func (l LoginToken) Kind() string {
	if l.obj == nil {
		return ""
	}
	return l.obj.Plan().Name
}
func (l LoginToken) Expires() (int32, bool) { return optInt32(l.obj, "expires") }
func (l LoginToken) Token() ([]byte, bool)  { return optBytes(l.obj, "token") }
func (l LoginToken) DCID() (int32, bool)    { return optInt32(l.obj, "dc_id") }
func (l LoginToken) Authorization() (Authorization, bool) {
	return AuthorizationOf(optObject(l.obj, "authorization"))
}

type ExportedAuthorization struct{ obj *tlpack.Object }

func ExportedAuthorizationOf(obj *tlpack.Object) (ExportedAuthorization, bool) {
	if !nameIs(obj, mask.AuthExportedAuthorization.String()) {
		return ExportedAuthorization{}, false
	}
	return ExportedAuthorization{obj: obj}, true
}

func (e ExportedAuthorization) Object() *tlpack.Object { return e.obj }
func (e ExportedAuthorization) ID() (int64, bool)      { return optInt64(e.obj, "id") }
func (e ExportedAuthorization) Bytes() ([]byte, bool)  { return optBytes(e.obj, "bytes") }

type AccountPassword struct{ obj *tlpack.Object }

func AccountPasswordOf(obj *tlpack.Object) (AccountPassword, bool) {
	if !nameIs(obj, mask.AccountPassword.String()) {
		return AccountPassword{}, false
	}
	return AccountPassword{obj: obj}, true
}

func (p AccountPassword) Object() *tlpack.Object      { return p.obj }
func (p AccountPassword) HasPassword() bool           { return optBool(p.obj, "has_password") }
func (p AccountPassword) SRPID() (int64, bool)        { return optInt64(p.obj, "srp_id") }
func (p AccountPassword) SRPB() ([]byte, bool)        { return optBytes(p.obj, "srp_B") }
func (p AccountPassword) CurrentAlgo() *tlpack.Object { return optObject(p.obj, "current_algo") }
func (p AccountPassword) Hint() (string, bool)        { return optString(p.obj, "hint") }

// --- Updates State & Difference views ---

type UpdatesState struct{ obj *tlpack.Object }

func UpdatesStateOf(obj *tlpack.Object) (UpdatesState, bool) {
	if !nameIs(obj, mask.UpdatesState.String()) {
		return UpdatesState{}, false
	}
	return UpdatesState{obj: obj}, true
}

func (s UpdatesState) Object() *tlpack.Object { return s.obj }
func (s UpdatesState) PTS() (int32, bool)     { return optInt32(s.obj, "pts") }
func (s UpdatesState) QTS() (int32, bool)     { return optInt32(s.obj, "qts") }
func (s UpdatesState) Date() (int32, bool)    { return optInt32(s.obj, "date") }
func (s UpdatesState) Seq() (int32, bool)     { return optInt32(s.obj, "seq") }

type UpdatesDifference struct{ obj *tlpack.Object }

func UpdatesDifferenceOf(obj *tlpack.Object) (UpdatesDifference, bool) {
	if !resultIs(obj, "updates.Difference") {
		return UpdatesDifference{}, false
	}
	return UpdatesDifference{obj: obj}, true
}

func (d UpdatesDifference) Object() *tlpack.Object { return d.obj }
func (d UpdatesDifference) Kind() string {
	if d.obj == nil {
		return ""
	}
	return d.obj.Plan().Name
}
func (d UpdatesDifference) Date() (int32, bool) { return optInt32(d.obj, "date") }
func (d UpdatesDifference) Seq() (int32, bool)  { return optInt32(d.obj, "seq") }
func (d UpdatesDifference) State() (UpdatesState, bool) {
	return UpdatesStateOf(optObject(d.obj, "state"))
}
func (d UpdatesDifference) IntermediateState() (UpdatesState, bool) {
	return UpdatesStateOf(optObject(d.obj, "intermediate_state"))
}
func (d UpdatesDifference) NewMessages() ([]tlpack.Value, bool) {
	return optList(d.obj, "new_messages")
}
func (d UpdatesDifference) OtherUpdates() ([]tlpack.Value, bool) {
	return optList(d.obj, "other_updates")
}
func (d UpdatesDifference) Users() ([]tlpack.Value, bool) { return optList(d.obj, "users") }
func (d UpdatesDifference) Chats() ([]tlpack.Value, bool) { return optList(d.obj, "chats") }

// --- Upload File view ---

type UploadFile struct{ obj *tlpack.Object }

func UploadFileOf(obj *tlpack.Object) (UploadFile, bool) {
	if !resultIs(obj, "upload.File") {
		return UploadFile{}, false
	}
	return UploadFile{obj: obj}, true
}

func (f UploadFile) Object() *tlpack.Object { return f.obj }
func (f UploadFile) Kind() string {
	if f.obj == nil {
		return ""
	}
	return f.obj.Plan().Name
}
func (f UploadFile) Bytes() ([]byte, bool)         { return optBytes(f.obj, "bytes") }
func (f UploadFile) MTime() (int32, bool)          { return optInt32(f.obj, "mtime") }
func (f UploadFile) Type() *tlpack.Object          { return optObject(f.obj, "type") }
func (f UploadFile) DCID() (int32, bool)           { return optInt32(f.obj, "dc_id") }
func (f UploadFile) FileToken() ([]byte, bool)     { return optBytes(f.obj, "file_token") }
func (f UploadFile) EncryptionKey() ([]byte, bool) { return optBytes(f.obj, "encryption_key") }
func (f UploadFile) EncryptionIV() ([]byte, bool)  { return optBytes(f.obj, "encryption_iv") }

func (f UploadFile) FileHashes() ([]FileHash, bool) {
	list, ok := optList(f.obj, "file_hashes")
	if !ok {
		return nil, false
	}
	out := make([]FileHash, 0, len(list))
	for _, item := range list {
		if obj, ok := item.Object(); ok {
			if fh, ok := FileHashOf(obj); ok {
				out = append(out, fh)
			}
		}
	}
	return out, true
}

type FileHash struct{ obj *tlpack.Object }

func FileHashOf(obj *tlpack.Object) (FileHash, bool) {
	if !nameIs(obj, "fileHash") {
		return FileHash{}, false
	}
	return FileHash{obj: obj}, true
}

func (h FileHash) Object() *tlpack.Object { return h.obj }
func (h FileHash) Offset() (int64, bool)  { return optInt64(h.obj, "offset") }
func (h FileHash) Limit() (int32, bool)   { return optInt32(h.obj, "limit") }
func (h FileHash) Hash() ([]byte, bool)   { return optBytes(h.obj, "hash") }

type UploadCdnFile struct{ obj *tlpack.Object }

func UploadCdnFileOf(obj *tlpack.Object) (UploadCdnFile, bool) {
	if !resultIs(obj, "upload.CdnFile") {
		return UploadCdnFile{}, false
	}
	return UploadCdnFile{obj: obj}, true
}

func (c UploadCdnFile) Object() *tlpack.Object { return c.obj }
func (c UploadCdnFile) Kind() string {
	if c.obj == nil {
		return ""
	}
	return c.obj.Plan().Name
}
func (c UploadCdnFile) Bytes() ([]byte, bool)        { return optBytes(c.obj, "bytes") }
func (c UploadCdnFile) RequestToken() ([]byte, bool) { return optBytes(c.obj, "request_token") }
