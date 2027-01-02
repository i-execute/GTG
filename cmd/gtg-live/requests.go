package main

import (
	"github.com/i-execute/GTG/internal/mask"
	"github.com/i-execute/GTG/tl"
)

func dynHelpGetConfig() tl.Dynamic {
	return tl.Dynamic{Name: mask.HelpGetConfig.String(), Fields: map[string]any{}}
}

func dynUpdatesGetState() tl.Dynamic {
	return tl.Dynamic{Name: mask.UpdatesGetState.String(), Fields: map[string]any{}}
}

func dynUpdatesGetDifference(pts, date, qts int32) tl.Dynamic {
	return tl.Dynamic{Name: mask.UpdatesGetDifference.String(), Fields: map[string]any{
		"flags": int32(0),
		"pts":   pts,
		"date":  date,
		"qts":   qts,
	}}
}

func dynUsersGetUsersSelf() tl.Dynamic {
	return tl.Dynamic{Name: mask.UsersGetUsers.String(), Fields: map[string]any{
		"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
	}}
}

func dynSendMessage(peer tl.Dynamic, text string, randomID int64) tl.Dynamic {
	return tl.Dynamic{Name: mask.MessagesSendMessage.String(), Fields: map[string]any{
		"flags":     int32(0),
		"peer":      peer,
		"message":   text,
		"random_id": randomID,
	}}
}

func dynEditMessage(peer tl.Dynamic, id int32, text string) tl.Dynamic {
	return tl.Dynamic{Name: mask.MessagesEditMessage.String(), Fields: map[string]any{
		"flags":   int32(1 << 11),
		"peer":    peer,
		"id":      id,
		"message": text,
	}}
}

func dynDeleteMessages(revoke bool, ids []any) tl.Dynamic {
	fields := map[string]any{"flags": int32(0), "id": ids}
	if revoke {
		fields["flags"] = int32(1 << 0)
		fields["revoke"] = true
	}
	return tl.Dynamic{Name: mask.MessagesDeleteMessages.String(), Fields: fields}
}

func dynChannelsDeleteMessages(channelID, accessHash int64, ids []any) tl.Dynamic {
	return tl.Dynamic{Name: mask.ChannelsDeleteMessages.String(), Fields: map[string]any{
		"channel": tl.Dynamic{Name: "inputChannel", Fields: map[string]any{
			"channel_id":  channelID,
			"access_hash": accessHash,
		}},
		"id": ids,
	}}
}

func dynSaveFilePart(fileID int64, part int32, data []byte) tl.Dynamic {
	return tl.Dynamic{Name: mask.UploadSaveFilePart.String(), Fields: map[string]any{
		"file_id":   fileID,
		"file_part": part,
		"bytes":     data,
	}}
}

func dynSaveBigFilePart(fileID int64, part, totalParts int32, data []byte) tl.Dynamic {
	return tl.Dynamic{Name: mask.UploadSaveBigFilePart.String(), Fields: map[string]any{
		"file_id":          fileID,
		"file_part":        part,
		"file_total_parts": totalParts,
		"bytes":            data,
	}}
}

func dynSendMedia(peer, media tl.Dynamic, text string, randomID int64) tl.Dynamic {
	return tl.Dynamic{Name: mask.MessagesSendMedia.String(), Fields: map[string]any{
		"flags":     int32(0),
		"peer":      peer,
		"media":     media,
		"message":   text,
		"random_id": randomID,
	}}
}

func dynUploadGetFile(location tl.Dynamic, offset int64, limit int32) tl.Dynamic {
	return tl.Dynamic{Name: mask.UploadGetFile.String(), Fields: map[string]any{
		"flags":    int32(0),
		"location": location,
		"offset":   offset,
		"limit":    limit,
	}}
}

func dynInputFileBig(id int64, parts int32, name string) tl.Dynamic {
	return tl.Dynamic{Name: "inputFileBig", Fields: map[string]any{
		"id":    id,
		"parts": parts,
		"name":  name,
	}}
}

func dynInputDocLocation(id, accessHash int64, fileRef []byte) tl.Dynamic {
	return tl.Dynamic{Name: "inputDocumentFileLocation", Fields: map[string]any{
		"id":             id,
		"access_hash":    accessHash,
		"file_reference": fileRef,
		"thumb_size":     "",
	}}
}
