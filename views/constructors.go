package views

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tlpack"
)

func resolveReg(reg *tlpack.Registry) *tlpack.Registry {
	if reg != nil {
		return reg
	}
	if cur := tlpack.Current(); cur != nil {
		return cur
	}
	return schema.BuiltinRegistry()
}

func randomID64() (int64, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return 0, err
	}
	return int64(binary.LittleEndian.Uint64(raw[:])), nil
}

// --- InputPeer / InputUser / InputChannel constructors ---

func InputPeerEmpty(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputPeerEmpty", nil)
}

func InputPeerSelf(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputPeerSelf", nil)
}

func InputPeerUser(reg *tlpack.Registry, userID, accessHash int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputPeerUser", map[string]tlpack.Value{
		"user_id":     tlpack.VInt64(userID),
		"access_hash": tlpack.VInt64(accessHash),
	})
}

func InputPeerChat(reg *tlpack.Registry, chatID int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputPeerChat", map[string]tlpack.Value{
		"chat_id": tlpack.VInt64(chatID),
	})
}

func InputPeerChannel(reg *tlpack.Registry, channelID, accessHash int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputPeerChannel", map[string]tlpack.Value{
		"channel_id":  tlpack.VInt64(channelID),
		"access_hash": tlpack.VInt64(accessHash),
	})
}

func InputUserEmpty(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputUserEmpty", nil)
}

func InputUserSelf(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputUserSelf", nil)
}

func InputUser(reg *tlpack.Registry, userID, accessHash int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputUser", map[string]tlpack.Value{
		"user_id":     tlpack.VInt64(userID),
		"access_hash": tlpack.VInt64(accessHash),
	})
}

func InputChannel(reg *tlpack.Registry, channelID, accessHash int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputChannel", map[string]tlpack.Value{
		"channel_id":  tlpack.VInt64(channelID),
		"access_hash": tlpack.VInt64(accessHash),
	})
}

// --- Core session / initialization RPCs ---

func HelpGetConfig(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.HelpGetConfig.String(), nil)
}

func InitConnection(reg *tlpack.Registry, apiID int32, deviceModel, systemVersion, appVersion, langCode string, query *tlpack.Object) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.InitConnection.String(), map[string]tlpack.Value{
		"api_id":           tlpack.VInt32(apiID),
		"device_model":     tlpack.VString(deviceModel),
		"system_version":   tlpack.VString(systemVersion),
		"app_version":      tlpack.VString(appVersion),
		"system_lang_code": tlpack.VString(langCode),
		"lang_pack":        tlpack.VString(""),
		"lang_code":        tlpack.VString(langCode),
		"query":            tlpack.VObject(query),
	})
}

func InvokeWithLayer(reg *tlpack.Registry, layer int32, query *tlpack.Object) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.InvokeWithLayer.String(), map[string]tlpack.Value{
		"layer": tlpack.VInt32(layer),
		"query": tlpack.VObject(query),
	})
}

func UsersGetUsers(reg *tlpack.Registry, ids ...*tlpack.Object) (*tlpack.Object, error) {
	items := make([]tlpack.Value, len(ids))
	for i, id := range ids {
		items[i] = tlpack.VObject(id)
	}
	return resolveReg(reg).Build(mask.UsersGetUsers.String(), map[string]tlpack.Value{
		"id": tlpack.VList(items),
	})
}

func UsersGetFullUser(reg *tlpack.Registry, id *tlpack.Object) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UsersGetFullUser.String(), map[string]tlpack.Value{
		"id": tlpack.VObject(id),
	})
}

// --- Auth & Login RPCs ---

func AuthImportBotAuthorization(reg *tlpack.Registry, apiID int32, apiHash, botToken string) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthImportBotAuthorization.String(), map[string]tlpack.Value{
		"flags":          tlpack.VInt32(0),
		"api_id":         tlpack.VInt32(apiID),
		"api_hash":       tlpack.VString(apiHash),
		"bot_auth_token": tlpack.VString(botToken),
	})
}

func CodeSettings(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build("codeSettings", nil)
}

func AuthSendCode(reg *tlpack.Registry, phone string, apiID int32, apiHash string) (*tlpack.Object, error) {
	r := resolveReg(reg)
	settings, err := CodeSettings(r)
	if err != nil {
		return nil, err
	}
	return r.Build(mask.AuthSendCode.String(), map[string]tlpack.Value{
		"phone_number": tlpack.VString(phone),
		"api_id":       tlpack.VInt32(apiID),
		"api_hash":     tlpack.VString(apiHash),
		"settings":     tlpack.VObject(settings),
	})
}

func AuthSignIn(reg *tlpack.Registry, phone, codeHash, code string) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthSignIn.String(), map[string]tlpack.Value{
		"phone_number":    tlpack.VString(phone),
		"phone_code_hash": tlpack.VString(codeHash),
		"phone_code":      tlpack.VString(code),
	})
}

func AuthSignUp(reg *tlpack.Registry, phone, codeHash, firstName, lastName string) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthSignUp.String(), map[string]tlpack.Value{
		"phone_number":    tlpack.VString(phone),
		"phone_code_hash": tlpack.VString(codeHash),
		"first_name":      tlpack.VString(firstName),
		"last_name":       tlpack.VString(lastName),
	})
}

func AccountGetPassword(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AccountGetPassword.String(), nil)
}

func InputCheckPasswordSRP(reg *tlpack.Registry, srpID int64, a, m1 []byte) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputCheckPasswordSRP", map[string]tlpack.Value{
		"srp_id": tlpack.VInt64(srpID),
		"A":      tlpack.VBytes(a),
		"M1":     tlpack.VBytes(m1),
	})
}

func AuthCheckPassword(reg *tlpack.Registry, srp *tlpack.Object) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthCheckPassword.String(), map[string]tlpack.Value{
		"password": tlpack.VObject(srp),
	})
}

func AuthExportLoginToken(reg *tlpack.Registry, apiID int32, apiHash string, exceptIDs []int64) (*tlpack.Object, error) {
	ids := make([]tlpack.Value, len(exceptIDs))
	for i, id := range exceptIDs {
		ids[i] = tlpack.VInt64(id)
	}
	return resolveReg(reg).Build(mask.AuthExportLoginToken.String(), map[string]tlpack.Value{
		"api_id":     tlpack.VInt32(apiID),
		"api_hash":   tlpack.VString(apiHash),
		"except_ids": tlpack.VList(ids),
	})
}

func AuthImportLoginToken(reg *tlpack.Registry, token []byte) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthImportLoginToken.String(), map[string]tlpack.Value{
		"token": tlpack.VBytes(token),
	})
}

func AuthAcceptLoginToken(reg *tlpack.Registry, token []byte) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthAcceptLoginToken.String(), map[string]tlpack.Value{
		"token": tlpack.VBytes(token),
	})
}

func AuthExportAuthorization(reg *tlpack.Registry, dcID int32) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthExportAuthorization.String(), map[string]tlpack.Value{
		"dc_id": tlpack.VInt32(dcID),
	})
}

func AuthImportAuthorization(reg *tlpack.Registry, id int64, data []byte) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthImportAuthorization.String(), map[string]tlpack.Value{
		"id":    tlpack.VInt64(id),
		"bytes": tlpack.VBytes(data),
	})
}

func AuthLogOut(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.AuthLogOut.String(), nil)
}

// --- Messaging & Contacts RPCs ---

type SendMessageOptions struct {
	Silent    bool
	NoWebPage bool
	ReplyTo   *tlpack.Object
	Entities  []tlpack.Value
	RandomID  int64
}

func MessagesSendMessage(reg *tlpack.Registry, peer *tlpack.Object, text string, opts SendMessageOptions) (*tlpack.Object, error) {
	rid := opts.RandomID
	if rid == 0 {
		var err error
		rid, err = randomID64()
		if err != nil {
			return nil, err
		}
	}
	fields := map[string]tlpack.Value{
		"peer":      tlpack.VObject(peer),
		"message":   tlpack.VString(text),
		"random_id": tlpack.VInt64(rid),
	}
	if opts.Silent {
		fields["silent"] = tlpack.VTrue()
	}
	if opts.NoWebPage {
		fields["no_webpage"] = tlpack.VTrue()
	}
	if opts.ReplyTo != nil {
		fields["reply_to"] = tlpack.VObject(opts.ReplyTo)
	}
	if len(opts.Entities) > 0 {
		fields["entities"] = tlpack.VList(opts.Entities)
	}
	return resolveReg(reg).Build(mask.MessagesSendMessage.String(), fields)
}

func MessagesEditMessage(reg *tlpack.Registry, peer *tlpack.Object, msgID int32, text string, entities []tlpack.Value) (*tlpack.Object, error) {
	fields := map[string]tlpack.Value{
		"peer":    tlpack.VObject(peer),
		"id":      tlpack.VInt32(msgID),
		"message": tlpack.VString(text),
	}
	if len(entities) > 0 {
		fields["entities"] = tlpack.VList(entities)
	}
	return resolveReg(reg).Build(mask.MessagesEditMessage.String(), fields)
}

func MessagesDeleteMessages(reg *tlpack.Registry, revoke bool, ids ...int32) (*tlpack.Object, error) {
	list := make([]tlpack.Value, len(ids))
	for i, id := range ids {
		list[i] = tlpack.VInt32(id)
	}
	fields := map[string]tlpack.Value{
		"id": tlpack.VList(list),
	}
	if revoke {
		fields["revoke"] = tlpack.VTrue()
	}
	return resolveReg(reg).Build(mask.MessagesDeleteMessages.String(), fields)
}

func ChannelsDeleteMessages(reg *tlpack.Registry, channel *tlpack.Object, ids ...int32) (*tlpack.Object, error) {
	list := make([]tlpack.Value, len(ids))
	for i, id := range ids {
		list[i] = tlpack.VInt32(id)
	}
	return resolveReg(reg).Build(mask.ChannelsDeleteMessages.String(), map[string]tlpack.Value{
		"channel": tlpack.VObject(channel),
		"id":      tlpack.VList(list),
	})
}

func MessagesForwardMessages(reg *tlpack.Registry, fromPeer, toPeer *tlpack.Object, ids []int32, dropAuthor bool) (*tlpack.Object, error) {
	idList := make([]tlpack.Value, len(ids))
	randList := make([]tlpack.Value, len(ids))
	for i, id := range ids {
		idList[i] = tlpack.VInt32(id)
		rid, err := randomID64()
		if err != nil {
			return nil, err
		}
		randList[i] = tlpack.VInt64(rid)
	}
	fields := map[string]tlpack.Value{
		"from_peer": tlpack.VObject(fromPeer),
		"to_peer":   tlpack.VObject(toPeer),
		"id":        tlpack.VList(idList),
		"random_id": tlpack.VList(randList),
	}
	if dropAuthor {
		fields["drop_author"] = tlpack.VTrue()
	}
	return resolveReg(reg).Build(mask.MessagesForwardMessages.String(), fields)
}

func MessagesGetHistory(reg *tlpack.Registry, peer *tlpack.Object, offsetID, limit int32) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.MessagesGetHistory.String(), map[string]tlpack.Value{
		"peer":        tlpack.VObject(peer),
		"offset_id":   tlpack.VInt32(offsetID),
		"offset_date": tlpack.VInt32(0),
		"add_offset":  tlpack.VInt32(0),
		"limit":       tlpack.VInt32(limit),
		"max_id":      tlpack.VInt32(0),
		"min_id":      tlpack.VInt32(0),
		"hash":        tlpack.VInt64(0),
	})
}

func MessagesGetDialogs(reg *tlpack.Registry, limit int32) (*tlpack.Object, error) {
	r := resolveReg(reg)
	empty, err := InputPeerEmpty(r)
	if err != nil {
		return nil, err
	}
	return r.Build(mask.MessagesGetDialogs.String(), map[string]tlpack.Value{
		"offset_date": tlpack.VInt32(0),
		"offset_id":   tlpack.VInt32(0),
		"offset_peer": tlpack.VObject(empty),
		"limit":       tlpack.VInt32(limit),
		"hash":        tlpack.VInt64(0),
	})
}

func ContactsResolveUsername(reg *tlpack.Registry, username string) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.ContactsResolveUsername.String(), map[string]tlpack.Value{
		"username": tlpack.VString(username),
	})
}

func InputReplyToMessage(reg *tlpack.Registry, msgID int32, quote string) (*tlpack.Object, error) {
	fields := map[string]tlpack.Value{
		"reply_to_msg_id": tlpack.VInt32(msgID),
	}
	if quote != "" {
		fields["quote_text"] = tlpack.VString(quote)
	}
	return resolveReg(reg).Build("inputReplyToMessage", fields)
}

// --- Updates RPCs ---

func UpdatesGetState(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UpdatesGetState.String(), nil)
}

func UpdatesGetDifference(reg *tlpack.Registry, pts, date, qts int32) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UpdatesGetDifference.String(), map[string]tlpack.Value{
		"pts":  tlpack.VInt32(pts),
		"date": tlpack.VInt32(date),
		"qts":  tlpack.VInt32(qts),
	})
}

// --- File Upload / Download RPCs ---

func UploadGetFile(reg *tlpack.Registry, location *tlpack.Object, offset int64, limit int32, precise bool) (*tlpack.Object, error) {
	return UploadGetFileWithOptions(reg, location, offset, limit, GetFileOptions{Precise: precise})
}

type GetFileOptions struct {
	Precise      bool
	CDNSupported bool
}

func UploadGetFileWithOptions(reg *tlpack.Registry, location *tlpack.Object, offset int64, limit int32, options GetFileOptions) (*tlpack.Object, error) {
	fields := map[string]tlpack.Value{
		"location": tlpack.VObject(location),
		"offset":   tlpack.VInt64(offset),
		"limit":    tlpack.VInt32(limit),
	}
	if options.Precise {
		fields["precise"] = tlpack.VTrue()
	}
	if options.CDNSupported {
		fields["cdn_supported"] = tlpack.VTrue()
	}
	return resolveReg(reg).Build(mask.UploadGetFile.String(), fields)
}

func UploadSaveFilePart(reg *tlpack.Registry, fileID int64, part int32, data []byte) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UploadSaveFilePart.String(), map[string]tlpack.Value{
		"file_id":   tlpack.VInt64(fileID),
		"file_part": tlpack.VInt32(part),
		"bytes":     tlpack.VBytes(data),
	})
}

func UploadSaveBigFilePart(reg *tlpack.Registry, fileID int64, part, totalParts int32, data []byte) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UploadSaveBigFilePart.String(), map[string]tlpack.Value{
		"file_id":          tlpack.VInt64(fileID),
		"file_part":        tlpack.VInt32(part),
		"file_total_parts": tlpack.VInt32(totalParts),
		"bytes":            tlpack.VBytes(data),
	})
}

func InputFile(reg *tlpack.Registry, id int64, parts int32, name, md5Checksum string) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputFile", map[string]tlpack.Value{
		"id":           tlpack.VInt64(id),
		"parts":        tlpack.VInt32(parts),
		"name":         tlpack.VString(name),
		"md5_checksum": tlpack.VString(md5Checksum),
	})
}

func InputFileBig(reg *tlpack.Registry, id int64, parts int32, name string) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputFileBig", map[string]tlpack.Value{
		"id":    tlpack.VInt64(id),
		"parts": tlpack.VInt32(parts),
		"name":  tlpack.VString(name),
	})
}

func InputDocumentFileLocation(reg *tlpack.Registry, id, accessHash int64, fileReference []byte, thumbSize string) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputDocumentFileLocation", map[string]tlpack.Value{
		"id":             tlpack.VInt64(id),
		"access_hash":    tlpack.VInt64(accessHash),
		"file_reference": tlpack.VBytes(fileReference),
		"thumb_size":     tlpack.VString(thumbSize),
	})
}

func InputPhotoFileLocation(reg *tlpack.Registry, id, accessHash int64, fileReference []byte, thumbSize string) (*tlpack.Object, error) {
	return resolveReg(reg).Build("inputPhotoFileLocation", map[string]tlpack.Value{
		"id":             tlpack.VInt64(id),
		"access_hash":    tlpack.VInt64(accessHash),
		"file_reference": tlpack.VBytes(fileReference),
		"thumb_size":     tlpack.VString(thumbSize),
	})
}

// --- MTProto Service constructors ---

func MsgsAck(reg *tlpack.Registry, msgIDs ...int64) (*tlpack.Object, error) {
	list := make([]tlpack.Value, len(msgIDs))
	for i, id := range msgIDs {
		list[i] = tlpack.VInt64(id)
	}
	return resolveReg(reg).Build("msgs_ack", map[string]tlpack.Value{
		"msg_ids": tlpack.VList(list),
	})
}

func PingDelayDisconnect(reg *tlpack.Registry, pingID int64, disconnectDelay int32) (*tlpack.Object, error) {
	return resolveReg(reg).Build("ping_delay_disconnect", map[string]tlpack.Value{
		"ping_id":          tlpack.VInt64(pingID),
		"disconnect_delay": tlpack.VInt32(disconnectDelay),
	})
}

func GetFutureSalts(reg *tlpack.Registry, num int32) (*tlpack.Object, error) {
	return resolveReg(reg).Build("get_future_salts", map[string]tlpack.Value{
		"num": tlpack.VInt32(num),
	})
}

func RPCDropAnswer(reg *tlpack.Registry, reqMsgID int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build("rpc_drop_answer", map[string]tlpack.Value{
		"req_msg_id": tlpack.VInt64(reqMsgID),
	})
}

func DestroySession(reg *tlpack.Registry, sessionID int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build("destroy_session", map[string]tlpack.Value{
		"session_id": tlpack.VInt64(sessionID),
	})
}

func DestroyAuthKey(reg *tlpack.Registry) (*tlpack.Object, error) {
	return resolveReg(reg).Build("destroy_auth_key", nil)
}

func MsgsStateReq(reg *tlpack.Registry, msgIDs ...int64) (*tlpack.Object, error) {
	list := make([]tlpack.Value, len(msgIDs))
	for i, id := range msgIDs {
		list[i] = tlpack.VInt64(id)
	}
	return resolveReg(reg).Build("msgs_state_req", map[string]tlpack.Value{
		"msg_ids": tlpack.VList(list),
	})
}

func MsgResendReq(reg *tlpack.Registry, msgIDs ...int64) (*tlpack.Object, error) {
	list := make([]tlpack.Value, len(msgIDs))
	for i, id := range msgIDs {
		list[i] = tlpack.VInt64(id)
	}
	return resolveReg(reg).Build("msg_resend_req", map[string]tlpack.Value{
		"msg_ids": tlpack.VList(list),
	})
}

func MsgsAllInfo(reg *tlpack.Registry, msgIDs []int64, info string) (*tlpack.Object, error) {
	list := make([]tlpack.Value, len(msgIDs))
	for i, id := range msgIDs {
		list[i] = tlpack.VInt64(id)
	}
	return resolveReg(reg).Build("msgs_all_info", map[string]tlpack.Value{
		"msg_ids": tlpack.VList(list),
		"info":    tlpack.VString(info),
	})
}

func UploadGetCdnFile(reg *tlpack.Registry, fileToken []byte, offset int64, limit int32) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UploadGetCdnFile.String(), map[string]tlpack.Value{
		"file_token": tlpack.VBytes(fileToken),
		"offset":     tlpack.VInt64(offset),
		"limit":      tlpack.VInt32(limit),
	})
}

func UploadReuploadCdnFile(reg *tlpack.Registry, fileToken, requestToken []byte) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UploadReuploadCdnFile.String(), map[string]tlpack.Value{
		"file_token":    tlpack.VBytes(fileToken),
		"request_token": tlpack.VBytes(requestToken),
	})
}

func UploadGetCdnFileHashes(reg *tlpack.Registry, fileToken []byte, offset int64) (*tlpack.Object, error) {
	return resolveReg(reg).Build(mask.UploadGetCdnFileHashes.String(), map[string]tlpack.Value{
		"file_token": tlpack.VBytes(fileToken),
		"offset":     tlpack.VInt64(offset),
	})
}

// Build is a convenience wrapper around reg.BuildAny for arbitrary TL methods
// or constructors not covered by a dedicated helper.
func Build(reg *tlpack.Registry, name string, params map[string]any) (*tlpack.Object, error) {
	obj, err := resolveReg(reg).BuildAny(name, params)
	if err != nil {
		return nil, fmt.Errorf("views.Build(%s): %w", name, err)
	}
	return obj, nil
}
