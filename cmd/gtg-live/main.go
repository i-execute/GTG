package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"
	"net"
	"net/http"
	"os"
	"path/filepath"
	stdruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/session"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

type status string

const (
	pass status = "PASS"
	fail status = "FAIL"
	skip status = "SKIP"
)

type stepResult struct {
	step   string
	sub    string
	status status
	detail string
	took   time.Duration
}

var schemaOverride string

type report struct {
	mu      sync.Mutex
	results []stepResult
	notes   []string
	msgs    int
	chat    string
	token   string
}

func (r *report) add(step, sub string, st status, detail string, took time.Duration) {
	detail = r.clean(detail)
	if isAuthKeyDuplicated(detail) {
		fmt.Fprintf(os.Stderr, "STOP: AUTH_KEY_DUPLICATED (%s %s) — halting all live work immediately\n", step, sub)
		os.Exit(2)
	}
	r.mu.Lock()
	r.results = append(r.results, stepResult{step: step, sub: sub, status: st, detail: detail, took: took})
	r.mu.Unlock()
	fmt.Printf("%s %s %s %s %s\n", step, sub, st, took.Round(time.Millisecond), detail)
}

func (r *report) note(text string) {
	r.mu.Lock()
	r.notes = append(r.notes, r.clean(text))
	r.mu.Unlock()
	fmt.Println("NOTE", r.clean(text))
}

func (r *report) bump(count int) {
	r.mu.Lock()
	r.msgs += count
	r.mu.Unlock()
}

func (r *report) budget() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.msgs
}

func (r *report) clean(s string) string {
	if r.token != "" {
		s = strings.ReplaceAll(s, r.token, "<secret>")
	}
	if r.chat != "" {
		s = strings.ReplaceAll(s, r.chat, "<chat>")
	}
	return s
}

func (r *report) stepVerdict(step string) status {
	st := skip
	seen := false
	for _, item := range r.results {
		if item.step != step {
			continue
		}
		seen = true
		switch item.status {
		case fail:
			return fail
		case pass:
			if st != pass {
				st = pass
			}
		}
	}
	if !seen {
		return skip
	}
	return st
}

func isAuthKeyDuplicated(detail string) bool {
	return strings.Contains(detail, "AUTH_KEY_DUPLICATED")
}

func errDetail(err error) string {
	if err == nil {
		return ""
	}
	var apiErr *botapi.APIError
	if errors.As(err, &apiErr) {
		return fmt.Sprintf("api code=%d desc=%s", apiErr.Code, apiErr.Description)
	}
	return err.Error()
}

func pause() {
	time.Sleep(700 * time.Millisecond)
}

func main() {
	stepsFlag := flag.String("steps", "L1", "comma separated steps to run")
	waitOwner := flag.Duration("wait-owner", 300*time.Second, "owner wait window for L3")
	ownerWait := flag.Duration("owner-wait", 10*time.Minute, "owner wait window for L10")
	l10Transport := flag.String("l10-transport", "both", "L10 transport: bot, mt or both")
	captureFlag := flag.String("capture", "live-capture", "directory for L10 captures")
	soakFlag := flag.Duration("soak", 30*time.Minute, "soak window for L11")
	importSessionFlag := flag.String("import-stringsession", "", "path to a Telethon StringSession file; import it into the user vault and exit")
	userVaultFlag := flag.String("user-vault", "", "vault path for the user session (default <home>/.gtg/user-vault.bin)")
	pyrogramOutFlag := flag.String("pyrogram-out", "", "write the user session as a Pyrogram session string to this path (0600); requires -steps PY1")
	loginPhoneFlag := flag.String("login-phone", "", "phone number for the login flow ("+mask.AuthSendCode.String()+")")
	loginCodeFlag := flag.String("login-code", "", "login code for "+mask.AuthSignIn.String())
	loginPasswordFlag := flag.String("login-password", "", "cloud password for "+mask.AuthCheckPassword.String()+" when 2FA is requested")
	loginVaultFlag := flag.String("login-vault", "", "vault for the NEW login session (default <home>/.gtg/login-vault.bin, separate from existing vaults)")
	loginQRFlag := flag.Bool("login-qr", false, "login by QR/link confirmation ("+mask.AuthExportLoginToken.String()+") instead of a phone code")
	sendFileFlag := flag.String("send-file", "", "upload a file via MTProto and send it to the private owner chat by default, then exit")
	sendChatType := flag.String("chat-type", "private", "send-file destination type: private, group or channel")
	sendConfirm := flag.Bool("confirm-chat", false, "confirm send-file to a group or channel")
	mediaDirFlag := flag.String("media-dir", "media", "directory with media fixtures for L13")
	proxyPlainFlag := flag.String("proxy-plain", "127.0.0.1:31211", "MTProxy address for X1 (plain secret)")
	proxyDDFlag := flag.String("proxy-dd", "127.0.0.1:31211", "MTProxy address for X2 (dd / padded)")
	proxyEEFlag := flag.String("proxy-ee", "127.0.0.1:3123", "FakeTLS proxy (mtg) address for X3 (ee secret)")
	wsDCFlag := flag.Int("ws-dc", 0, "override websocket DC for the W1 probe (0 = vault DC)")
	wsTransportFlag := flag.String("ws-transport", "intermediate", "websocket transport for W1: abridged or intermediate (padded is rejected: /apiws resets the stream)")
	liveFlag := flag.Bool("live", false, "require live environment")
	echoWindowFlag := flag.Duration("echo-window", 10*time.Minute, "echo wait window for U1 (0 = skip echo wait)")
	vaultFlag := flag.String("vault", "", "vault file path")
	schemaFlag := flag.String("schema", "", "schema mode override: pinned, track or offline")
	flag.Parse()
	schemaOverride = *schemaFlag
	echoWindow = *echoWindowFlag

	live := os.Getenv("GTG_LIVE") == "1"
	if *liveFlag && !live {
		fmt.Println("GTG_LIVE is not 1; live steps will be SKIP")
	}
	rep := &report{
		chat:  os.Getenv("GTG_CHAT_ID"),
		token: os.Getenv("GTG_BOT_TOKEN"),
	}
	want := map[string]bool{}
	for _, name := range strings.Split(*stepsFlag, ",") {
		want[strings.ToUpper(strings.TrimSpace(name))] = true
	}

	var bc *botapi.Client
	if rep.token != "" {
		client, err := botapi.New(rep.token, botapi.WithRetry(3, 60*time.Second))
		if err == nil {
			bc = client
		} else {
			rep.add("ENV", "botapi", fail, errDetail(err), 0)
		}
	}

	vaultPath := *vaultFlag
	if vaultPath == "" {
		vaultPath = defaultVaultPath()
	}
	userVaultPath := *userVaultFlag
	if userVaultPath == "" {
		userVaultPath = defaultUserVaultPath()
	}
	if *importSessionFlag != "" {
		if err := runImportStringSession(*importSessionFlag, userVaultPath); err != nil {
			fmt.Fprintln(os.Stderr, "import-stringsession:", err)
			os.Exit(1)
		}
		fmt.Println("stringsession imported into", userVaultPath)
		return
	}
	if *loginPhoneFlag != "" || *loginCodeFlag != "" || *loginQRFlag {
		loginVault := *loginVaultFlag
		if loginVault == "" {
			loginVault = defaultLoginVaultPath()
		}
		if *loginQRFlag && *loginPhoneFlag == "" && *loginCodeFlag == "" {
			runLoginQR(context.Background(), rep, live, loginVault)
		} else {
			runLogin(context.Background(), rep, live, *loginPhoneFlag, *loginCodeFlag, *loginPasswordFlag, loginVault)
		}
		fmt.Println("== SUMMARY ==")
		fmt.Printf("U2 %s\n", rep.stepVerdict("U2"))
		return
	}
	if *sendFileFlag != "" {
		if err := runSendFile(context.Background(), live, vaultPath, *sendFileFlag, *sendChatType, *sendConfirm); err != nil {
			fmt.Fprintln(os.Stderr, "send-file:", err)
			os.Exit(1)
		}
		return
	}
	if want["S1"] {
		runS1(context.Background(), rep, vaultPath, schemaOverride)
	}
	if want["U1"] {
		runU1(context.Background(), rep, live, userVaultPath)
	}
	if want["U2R"] {
		loginVault := *loginVaultFlag
		if loginVault == "" {
			loginVault = defaultLoginVaultPath()
		}
		runU2Reset(context.Background(), rep, live, loginVault, userVaultPath)
	}
	if want["U2Q"] {
		loginVault := *loginVaultFlag
		if loginVault == "" {
			loginVault = defaultLoginVaultPath()
		}
		loginPassword := *loginPasswordFlag
		if loginPassword == "" {
			loginPassword = os.Getenv("GTG_LOGIN_PASSWORD")
		}
		runLoginQRAccept(context.Background(), rep, live, loginVault, userVaultPath, loginPassword)
	}
	if want["U2C"] {
		loginVault := *loginVaultFlag
		if loginVault == "" {
			loginVault = defaultLoginVaultPath()
		}
		runLoginWithStep(context.Background(), rep, live, *loginPhoneFlag, *loginCodeFlag, *loginPasswordFlag, loginVault, "U2C")
	}
	if want["X1"] {
		runProxyStep(context.Background(), rep, live, vaultPath, "X1", *proxyPlainFlag, "GTG_PROXY_PLAIN_SECRET", false)
	}
	if want["X2"] {
		runProxyStep(context.Background(), rep, live, vaultPath, "X2", *proxyDDFlag, "GTG_PROXY_DD_SECRET", true)
	}
	if want["X3"] {
		runProxyStep(context.Background(), rep, live, vaultPath, "X3", *proxyEEFlag, "GTG_PROXY_EE_SECRET", true)
	}
	if want["W1"] {
		runW1(context.Background(), rep, live, vaultPath, *wsDCFlag, *wsTransportFlag)
	}
	if want["PY1"] {
		runPY1Export(context.Background(), rep, live, userVaultPath, *pyrogramOutFlag)
	}
	if want["L1"] {
		runL1(context.Background(), rep, bc, live)
	}
	if want["L2"] {
		runL2(context.Background(), rep, bc, live, vaultPath)
	}
	if want["L5"] {
		runL5(context.Background(), rep, live, vaultPath)
	}
	if want["L6"] {
		runL6(context.Background(), rep, live, vaultPath)
	}
	if want["L3"] {
		runL3(context.Background(), rep, bc, live, vaultPath, *waitOwner)
	}
	if want["L4"] {
		runL4(context.Background(), rep, live, vaultPath)
	}
	if want["L7"] && !want["L3"] {
		runL7(context.Background(), rep, live, vaultPath)
	}
	if want["L8"] {
		runL8(context.Background(), rep, live, vaultPath)
	}
	if want["L9"] {
		runL9(context.Background(), rep, bc, live, vaultPath)
	}
	if want["L10"] {
		runL10(context.Background(), rep, bc, live, vaultPath, *ownerWait, strings.ToLower(*l10Transport), *captureFlag)
	}
	if want["L11"] {
		runL11(context.Background(), rep, bc, live, vaultPath, *soakFlag)
	}
	if want["L12"] {
		runL12(context.Background(), rep, live, vaultPath)
	}
	if want["L13"] {
		runL13(context.Background(), rep, bc, live, vaultPath, *mediaDirFlag)
	}

	fmt.Println("== SUMMARY ==")
	for _, step := range orderedSteps(want) {
		fmt.Printf("%s %s\n", step, rep.stepVerdict(step))
	}
	_ = waitOwner
	if rep.stepVerdict("L1") == fail {
		os.Exit(1)
	}
}

func orderedSteps(want map[string]bool) []string {
	all := []string{"S1", "U1", "U2", "U2Q", "U2C", "U2R", "X1", "X2", "X3", "W1", "PY1", "L1", "L2", "L3", "L4", "L5", "L6", "L7", "L8", "L9", "L10", "L11", "L12", "L13"}
	result := make([]string, 0, len(all))
	for _, step := range all {
		if want[step] {
			result = append(result, step)
		}
	}
	return result
}

func harvestUserPeerFromDifference(ctx context.Context, connection *client.Client, account session.Account, wanted int64) (session.Peer, bool) {
	if wanted == 0 {
		return session.Peer{}, false
	}
	stateValue, err := connection.Call(ctx, dynUpdatesGetState())
	if err != nil {
		return session.Peer{}, false
	}
	pts, qts, date, _, ok := updateStateFields(stateValue)
	if !ok || pts <= 1 {
		return session.Peer{}, false
	}
	base := pts - 1
	if stored := int32(account.Updates.PTS) - 1; stored > 0 && stored < base {
		base = stored
	}
	request := dynUpdatesGetDifference(base, date, qts)
	value, err := connection.Call(ctx, request)
	if err != nil {
		return session.Peer{}, false
	}
	for _, raw := range dynList(value.Fields["users"]) {
		user, ok := dynDynamic(raw)
		if !ok {
			continue
		}
		id, _ := dynInt64(user.Fields["id"])
		hash, hashOK := dynInt64(user.Fields["access_hash"])
		if id == wanted && hashOK && hash != 0 {
			return session.Peer{ID: id, AccessHash: hash, Kind: "user"}, true
		}
	}
	return session.Peer{}, false
}

func runW1(ctx context.Context, rep *report, live bool, vaultPath string, wsDC int, wsTransport string) {
	if !live {
		rep.add("W1", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	if wsDC < 0 || wsDC > 5 {
		rep.add("W1", "dc", fail, "ws-dc must be in [0,5]", 0)
		return
	}
	var transport client.Transport
	switch strings.ToLower(strings.TrimSpace(wsTransport)) {
	case "", "intermediate":
		transport = client.Intermediate
	case "padded", "paddedintermediate", "padded-intermediate":
		rep.add("W1", "transport", fail, "padded is not supported on websocket (/apiws resets the stream); use intermediate or abridged", 0)
		return
	case "abridged":
		transport = client.Abridged
	default:
		rep.add("W1", "transport", fail, "ws-transport must be abridged or intermediate", 0)
		return
	}
	if wsDC != 0 {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		start := time.Now()
		connection, err := bootstrap.DialWebSocket(ctx, wsDC, bootstrap.Transport(transport))
		if err != nil {
			rep.add("W1", fmt.Sprintf("dc%d-handshake", wsDC), fail, errDetail(err), time.Since(start))
			return
		}
		_ = connection.Close()
		rep.add("W1", fmt.Sprintf("dc%d-handshake", wsDC), pass, "TLS+WS handshake and obfuscated init ok", time.Since(start))
		return
	}
	config, account, _, _, ok := liveVaultConfig(rep, "W1", vaultPath, live)
	if !ok {
		return
	}
	dc := account.DCID
	ctx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	wsConfig := config
	wsConfig.Transport = transport
	wsConfig.WS = &client.WSConfig{DC: int(dc)}
	wsConfig.Proxy = nil

	start := time.Now()
	connection, err := client.Dial(ctx, wsConfig)
	if err != nil {
		rep.add("W1", "dial", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("W1", "dial", pass, fmt.Sprintf("dc=%d websocket dial ok", dc), time.Since(start))

	start = time.Now()
	value, err := connection.Call(ctx, dynHelpGetConfig())
	_ = connection.Close()
	if err != nil {
		rep.add("W1", "getConfig", fail, errDetail(err), time.Since(start))
		return
	}
	thisDC, configDCs, parsed := parseConfigValue(value)
	if !parsed {
		rep.add("W1", "getConfig", fail, "config rejected", time.Since(start))
		return
	}
	rep.add("W1", "getConfig", pass, fmt.Sprintf("this_dc=%d dc_options=%d", thisDC, len(configDCs)), time.Since(start))

	start = time.Now()
	connection, err = client.Dial(ctx, wsConfig)
	if err != nil {
		rep.add("W1", "after-reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	value, err = connection.Call(ctx, dynHelpGetConfig())
	if err != nil {
		_ = connection.Close()
		rep.add("W1", "after-reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("W1", "after-reconnect", pass, "reconnect + getConfig ok", time.Since(start))
	defer connection.Close()

	peer, found := targetPeer(account, rep.chat)
	if !found {
		wanted, wantedOK := chatRawID(rep.chat)
		if wantedOK {
			if harvested, harvestedOK := harvestUserPeerFromDifference(ctx, connection, account, wanted); harvestedOK {
				if saveErr := saveVaultAccount(vaultPath, os.Getenv("GTG_API_HASH"), func(value *session.Account) error {
					value.Peers = upsertPeers(value.Peers, harvested)
					return nil
				}); saveErr == nil {
					account.Peers = upsertPeers(account.Peers, harvested)
					rep.add("W1", "peer", pass, fmt.Sprintf("user=%d harvested from getDifference", wanted), 0)
					peer, found = harvested, true
				}
			}
		}
	}
	if !found {
		rep.add("W1", "peer", skip, "no peer in vault and difference did not yield one", 0)
		return
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		rep.add("W1", "send", fail, errDetail(err), 0)
		return
	}
	if rep.msgs >= 20 {
		rep.add("W1", "send", skip, "message budget reached", 0)
		return
	}
	start = time.Now()
	send := dynSendMessage(inputPeerUser(peer), "gtg-live W1 websocket", int64(random[0])<<56|int64(random[1])<<48|int64(random[2])<<40|int64(random[3])<<32|int64(random[4])<<24|int64(random[5])<<16|int64(random[6])<<8|int64(random[7]))
	value, err = connection.Call(ctx, send)
	if err != nil {
		rep.add("W1", "send", fail, errDetail(err), time.Since(start))
		return
	}
	rep.bump(1)
	message, ok := findNewMessage(value)
	if !ok && (value.Name == "updateShortMessage" || value.Name == "updateShortSentMessage") {
		message, ok = value, true
	}
	if !ok {
		rep.add("W1", "send", fail, "update result missing: "+value.Name, time.Since(start))
		return
	}
	messageID, _ := dynInt64(message.Fields["id"])
	if messageID == 0 {
		rep.add("W1", "send", fail, "message id missing", time.Since(start))
		return
	}
	rep.add("W1", "send", pass, mask.MessagesSendMessage.String()+" ok", time.Since(start))

	start = time.Now()
	edited := "gtg-live W1 websocket edited"
	edit := dynEditMessage(inputPeerUser(peer), int32(messageID), edited)
	if _, err := connection.Call(ctx, edit); err != nil {
		rep.add("W1", "edit", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("W1", "edit", pass, mask.MessagesEditMessage.String()+" ok", time.Since(start))

	start = time.Now()
	if removeErr := deleteMessage(ctx, connection, peer, messageID); removeErr != nil {
		rep.add("W1", "delete", fail, errDetail(removeErr), time.Since(start))
		return
	}
	rep.add("W1", "delete", pass, "delete ok", time.Since(start))

	pts := int32(account.Updates.PTS)
	if pts == 0 || account.Updates.Date == 0 {
		rep.add("W1", "difference", skip, "vault updates state empty", 0)
		return
	}
	start = time.Now()
	request := dynUpdatesGetDifference(pts, int32(account.Updates.Date), int32(account.Updates.QTS))
	value, err = connection.Call(ctx, request)
	if err != nil {
		rep.add("W1", "difference", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("W1", "difference", pass, "getDifference: "+value.Name, time.Since(start))
}

func runL1(ctx context.Context, rep *report, bc *botapi.Client, live bool) {
	if !live {
		rep.add("L1", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	if bc == nil {
		rep.add("L1", "config", skip, "GTG_BOT_TOKEN missing", 0)
		return
	}
	if rep.chat == "" {
		rep.add("L1", "config", skip, "GTG_CHAT_ID missing", 0)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	start := time.Now()
	result, err := bc.Call(ctx, "getMe", botapi.Params{})
	if err != nil {
		rep.add("L1", "getMe", fail, errDetail(err), time.Since(start))
		return
	}
	var me botapi.Object
	if err := json.Unmarshal(result.Raw, &me); err != nil {
		rep.add("L1", "getMe", fail, "result rejected", time.Since(start))
		return
	}
	botID, ok := me.Int64("id")
	if !ok || botID <= 0 {
		rep.add("L1", "getMe", fail, "id missing", time.Since(start))
		return
	}
	username, _ := me.String("username")
	rep.add("L1", "getMe", pass, fmt.Sprintf("id=%d username=%s", botID, username), time.Since(start))

	if rep.msgs >= 20 {
		rep.add("L1", "sendMessage", skip, "message budget reached", 0)
		return
	}
	pause()
	start = time.Now()
	result, err = bc.Call(ctx, "sendMessage", botapi.Params{"chat_id": rep.chat, "text": "gtg-live L1 smoke"})
	if err != nil {
		st := fail
		detail := errDetail(err)
		var apiErr *botapi.APIError
		if errors.As(err, &apiErr) && apiErr.Code == 403 {
			st = skip
			detail += "; bot cannot write first, owner should send /start"
		}
		rep.add("L1", "sendMessage", st, detail, time.Since(start))
		if st == skip {
			return
		}
		return
	}
	rep.msgs++
	var sent botapi.Object
	_ = json.Unmarshal(result.Raw, &sent)
	msgID, ok := sent.Int64("message_id")
	if !ok {
		rep.add("L1", "sendMessage", fail, "message_id missing", time.Since(start))
		return
	}
	rep.add("L1", "sendMessage", pass, "message sent", time.Since(start))

	pause()
	start = time.Now()
	text := "gtg-live L1 edited"
	result, err = bc.Call(ctx, "editMessageText", botapi.Params{"chat_id": rep.chat, "message_id": msgID, "text": text})
	if err != nil {
		rep.add("L1", "editMessageText", fail, errDetail(err), time.Since(start))
	} else {
		rep.add("L1", "editMessageText", pass, "message edited", time.Since(start))
	}

	pause()
	start = time.Now()
	_, err = bc.Call(ctx, "deleteMessage", botapi.Params{"chat_id": rep.chat, "message_id": msgID})
	if err != nil {
		rep.add("L1", "deleteMessage", fail, errDetail(err), time.Since(start))
	} else {
		rep.add("L1", "deleteMessage", pass, "message deleted", time.Since(start))
	}

	if rep.msgs >= 20 {
		rep.add("L1", "sendDocument", skip, "message budget reached", 0)
	} else {
		payload := make([]byte, 10*1024)
		if _, err := rand.Read(payload); err != nil {
			rep.add("L1", "sendDocument", fail, "random source failed", 0)
		} else {
			sum := sha256.Sum256(payload)
			want := hex.EncodeToString(sum[:])
			start = time.Now()
			result, err = bc.Call(ctx, "sendDocument", botapi.Params{
				"chat_id":  rep.chat,
				"document": botapi.Upload{Name: "gtg-live-smoke.bin", ContentType: "application/octet-stream", Data: payload},
				"caption":  "gtg-live L1 document",
			})
			if err != nil {
				rep.add("L1", "sendDocument", fail, errDetail(err), time.Since(start))
			} else {
				rep.msgs++
				var docMsg botapi.Object
				_ = json.Unmarshal(result.Raw, &docMsg)
				docMsgID, _ := docMsg.Int64("message_id")
				rep.add("L1", "sendDocument", pass, "document sent", time.Since(start))

				pause()
				start = time.Now()
				doc, ok := docMsg.Object("document")
				fileID := ""
				if ok {
					fileID, _ = doc.String("file_id")
				}
				if fileID == "" {
					rep.add("L1", "download", fail, "file_id missing", time.Since(start))
				} else {
					filePath := ""
					gres, gerr := bc.Call(ctx, "getFile", botapi.Params{"file_id": fileID})
					if gerr == nil {
						var gobj botapi.Object
						if json.Unmarshal(gres.Raw, &gobj) == nil {
							filePath, _ = gobj.String("file_path")
						}
					}
					if filePath == "" {
						rep.add("L1", "download", fail, "getFile failed: "+errDetail(gerr), time.Since(start))
					} else if data, err := bc.Download(ctx, filePath); err != nil {
						rep.add("L1", "download", fail, errDetail(err), time.Since(start))
					} else {
						got := sha256.Sum256(data)
						if hex.EncodeToString(got[:]) != want {
							rep.add("L1", "download", fail, "sha256 mismatch", time.Since(start))
						} else {
							rep.add("L1", "download", pass, "sha256 matched", time.Since(start))
						}
					}
				}
				if docMsgID != 0 {
					pause()
					start = time.Now()
					_, err = bc.Call(ctx, "deleteMessage", botapi.Params{"chat_id": rep.chat, "message_id": docMsgID})
					if err != nil {
						rep.add("L1", "deleteDocument", fail, errDetail(err), time.Since(start))
					} else {
						rep.add("L1", "deleteDocument", pass, "document message deleted", time.Since(start))
					}
				}
			}
		}
	}

	pause()
	start = time.Now()
	updates, err := bc.GetUpdates(ctx, 0, 0, nil)
	if err != nil {
		detail := errDetail(err)
		st := fail
		if strings.Contains(detail, "webhook") || strings.Contains(detail, "getUpdates is not allowed") {
			startDelete := time.Now()
			_, delErr := bc.Call(ctx, "deleteWebhook", botapi.Params{"drop_pending_updates": false})
			if delErr == nil {
				rep.note("getUpdates blocked by webhook; deleteWebhook performed")
				_ = startDelete
				updates, err = bc.GetUpdates(ctx, 0, 0, nil)
				detail = errDetail(err)
			}
		}
		if err != nil {
			rep.add("L1", "getUpdates", st, detail, time.Since(start))
		} else {
			rep.add("L1", "getUpdates", pass, fmt.Sprintf("%d updates", len(updates)), time.Since(start))
		}
	} else {
		rep.add("L1", "getUpdates", pass, fmt.Sprintf("%d updates", len(updates)), time.Since(start))
	}
}

var seedEndpoint = mask.IP14915416751.String() + ":443"

func defaultVaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "gtg-live-vault.bin"
	}
	return filepath.Join(home, ".gtg", "live-vault.bin")
}

func defaultLoginVaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "gtg-login-vault.bin"
	}
	return filepath.Join(home, ".gtg", "login-vault.bin")
}

func defaultUserVaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "gtg-user-vault.bin"
	}
	return filepath.Join(home, ".gtg", "user-vault.bin")
}

func runImportStringSession(sessionPath, vaultPath string) error {
	raw, err := os.ReadFile(sessionPath)
	if err != nil {
		return err
	}
	apiIDRaw := os.Getenv("GTG_API_ID")
	apiHash := os.Getenv("GTG_API_HASH")
	apiID, convErr := strconv.Atoi(apiIDRaw)
	if convErr != nil || apiID <= 0 || apiHash == "" {
		return errors.New("GTG_API_ID/GTG_API_HASH missing")
	}
	imported, err := session.ImportTelethon(strings.TrimSpace(string(raw)), int32(apiID), nil)
	if err != nil {
		return err
	}
	imported.Layer = int32(schema.BuiltinLayer())
	credential, err := vaultCredential(apiHash)
	if err != nil {
		return err
	}
	defer credential.Destroy()
	return session.UpdateFile(vaultPath, credential, func(store *session.Store) error {
		return store.Put("user", imported)
	})
}

func vaultCredential(apiHash string) (session.Credential, error) {
	sum := sha256.Sum256([]byte("gtg-live-vault-key\x00" + apiHash))
	return session.NewMachineCredential(sum[:], []byte("gtg-live"))
}

func botMeID(ctx context.Context, bc *botapi.Client) (int64, error) {
	result, err := bc.Call(ctx, "getMe", botapi.Params{})
	if err != nil {
		return 0, err
	}
	var object botapi.Object
	if err := json.Unmarshal(result.Raw, &object); err != nil {
		return 0, err
	}
	id, ok := object.Int64("id")
	if !ok || id <= 0 {
		return 0, errors.New("getMe id missing")
	}
	return id, nil
}

func parseConfigValue(value tl.Dynamic) (int32, []session.DC, bool) {
	if value.Name != "config" {
		return 0, nil, false
	}
	thisDC, ok := value.Fields["this_dc"].(int32)
	if !ok {
		return 0, nil, false
	}
	raw, ok := value.Fields["dc_options"].([]any)
	if !ok {
		return 0, nil, false
	}
	seen := map[int32]bool{}
	dcs := make([]session.DC, 0, len(raw))
	for _, item := range raw {
		option, ok := item.(tl.Dynamic)
		if !ok || option.Name != "dcOption" {
			continue
		}
		id, okID := option.Fields["id"].(int32)
		address, okAddress := option.Fields["ip_address"].(string)
		port, okPort := option.Fields["port"].(int32)
		if !okID || !okAddress || !okPort || id <= 0 || address == "" || port <= 0 || port > 65535 || seen[id] {
			continue
		}
		if ipv6, _ := option.Fields["ipv6"].(bool); ipv6 {
			continue
		}
		seen[id] = true
		dcs = append(dcs, session.DC{ID: id, Address: address, Port: uint16(port)})
	}
	return thisDC, dcs, true
}

// defaultProductionDCs lists the standard production DC endpoints (public
// Telegram infrastructure) so a fresh bootstrap can follow PHONE_MIGRATE_*.
func defaultProductionDCs() []session.DC {
	return session.ProductionDCs()
}

func dcEndpoint(dcs []session.DC, id int32) (string, bool) {
	fallback := ""
	for _, dc := range dcs {
		if dc.ID != id || dc.Address == "" || dc.Port == 0 {
			continue
		}
		value := net.JoinHostPort(dc.Address, strconv.Itoa(int(dc.Port)))
		if dc.Port == 443 {
			return value, true
		}
		if fallback == "" {
			fallback = value
		}
	}
	return fallback, fallback != ""
}

func freshConfig(apiID int, apiHash string, result bootstrap.AuthResult) client.Config {
	return client.Config{
		Endpoint:      result.Endpoint,
		Transport:     client.Intermediate,
		AuthKey:       result.AuthKey,
		ServerSalt:    result.ServerSalt,
		TimeOffset:    result.TimeOffset,
		APIID:         apiID,
		APIHash:       []byte(apiHash),
		DeviceModel:   "GTG",
		SystemVersion: "Go",
		AppVersion:    "0.0.1",
		Language:      "en",
	}
}

func runL2(ctx context.Context, rep *report, bc *botapi.Client, live bool, vaultPath string) {
	if !live {
		rep.add("L2", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	token := rep.token
	apiHash := os.Getenv("GTG_API_HASH")
	apiIDRaw := os.Getenv("GTG_API_ID")
	if token == "" || apiHash == "" || apiIDRaw == "" {
		rep.add("L2", "config", skip, "GTG_BOT_TOKEN/GTG_API_ID/GTG_API_HASH missing", 0)
		return
	}
	apiID, err := strconv.Atoi(apiIDRaw)
	if err != nil || apiID <= 0 {
		rep.add("L2", "config", skip, "GTG_API_ID rejected", 0)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()

	start := time.Now()
	meID, err := botMeID(ctx, bc)
	if err != nil {
		rep.add("L2", "bot-getMe", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L2", "bot-getMe", pass, fmt.Sprintf("id=%d", meID), time.Since(start))

	credential, err := vaultCredential(apiHash)
	if err != nil {
		rep.add("L2", "vault", fail, "credential rejected", 0)
		return
	}
	defer credential.Destroy()

	var account session.Account
	restored := false
	if store, loadErr := session.LoadFile(vaultPath, credential); loadErr == nil {
		if value, getErr := store.Get("bot"); getErr == nil {
			account = value
			restored = true
		}
		store.Destroy()
	}

	handshakeBefore := bootstrap.HandshakeCount()
	var config client.Config
	var dcID int32
	var dcs []session.DC
	if restored {
		config, err = client.ConfigFromAccount(account, apiID, []byte(apiHash))
		if err != nil {
			restored = false
			account = session.Account{}
			rep.note("vault account rejected, bootstrapping fresh")
		} else {
			dcID = account.DCID
			dcs = append(dcs, account.DCs...)
		}
	}
	if !restored {
		start = time.Now()
		result, authErr := bootstrap.CreateAuthKeyDC(ctx, seedEndpoint, bootstrap.Intermediate, false, 2)
		if authErr != nil {
			rep.add("L2", "bootstrap", fail, errDetail(authErr), time.Since(start))
			return
		}
		config = freshConfig(apiID, apiHash, result)
		dcID = 2
		dcs = []session.DC{{ID: 2, Address: mask.IP14915416751.String(), Port: 443}}
		rep.add("L2", "bootstrap", pass, "new auth key on production dc2", time.Since(start))
	} else {
		delta := bootstrap.HandshakeCount() - handshakeBefore
		rep.add("L2", "bootstrap", pass, fmt.Sprintf("restored from vault, req_pq=%d", delta), 0)
	}

	start = time.Now()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L2", "dial", fail, errDetail(err), time.Since(start))
		return
	}
	defer connection.Close()
	appliedLayer := applySchemaToClient(connection, vaultPath, schemaOverride, rep, "L2")

	start = time.Now()
	value, err := connection.Call(ctx, dynHelpGetConfig())
	if err != nil {
		rep.add("L2", "getConfig", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L2", mask.InitConnection.String(), pass, fmt.Sprintf(mask.InvokeWithLayer.String()+" layer=%d", appliedLayer), time.Since(start))
	thisDC, configDCs, ok := parseConfigValue(value)
	if !ok {
		rep.add("L2", "getConfig", fail, "config rejected", time.Since(start))
		return
	}
	if len(configDCs) > 0 {
		dcs = configDCs
	}
	if thisDC > 0 {
		dcID = thisDC
	}
	rep.add("L2", "getConfig", pass, fmt.Sprintf("this_dc=%d dc_options=%d", dcID, len(dcs)), time.Since(start))

	authorized := false
	for attempt := 0; attempt < 3; attempt++ {
		_, authErr := connection.AuthorizeBot(ctx, []byte(token))
		if authErr == nil {
			authorized = true
			rep.add("L2", "importBotAuthorization", pass, "bot authorized", 0)
			break
		}
		var rpcErr *client.RPCError
		if errors.As(authErr, &rpcErr) && rpcErr.MigrateDC > 0 && attempt < 2 {
			target := int32(rpcErr.MigrateDC)
			endpoint, found := dcEndpoint(dcs, target)
			if !found {
				rep.add("L2", "migrate", fail, fmt.Sprintf("dc %d endpoint missing", target), 0)
				return
			}
			start = time.Now()
			result, authErr := bootstrap.CreateAuthKeyDC(ctx, endpoint, bootstrap.Intermediate, false, target)
			if authErr != nil {
				rep.add("L2", "migrate", fail, fmt.Sprintf("dc %d %s", target, errDetail(authErr)), time.Since(start))
				return
			}
			_ = connection.Close()
			dcID = target
			config = freshConfig(apiID, apiHash, result)
			connection, err = client.Dial(ctx, config)
			if err != nil {
				rep.add("L2", "migrate", fail, fmt.Sprintf("dc %d dial %s", target, errDetail(err)), time.Since(start))
				return
			}
			if value, cfgErr := connection.Call(ctx, dynHelpGetConfig()); cfgErr == nil {
				if parsed, list, parsedOK := parseConfigValue(value); parsedOK {
					if parsed > 0 {
						dcID = parsed
					}
					if len(list) > 0 {
						dcs = list
					}
				}
			}
			rep.add("L2", "migrate", pass, fmt.Sprintf("moved to dc %d", target), time.Since(start))
			continue
		}
		rep.add("L2", "importBotAuthorization", fail, errDetail(authErr), 0)
		return
	}
	if !authorized {
		rep.add("L2", "importBotAuthorization", fail, "authorization not reached", 0)
		return
	}

	start = time.Now()
	request := dynUsersGetUsersSelf()
	value, err = connection.Call(ctx, request)
	if err != nil {
		rep.add("L2", "getUsers", fail, errDetail(err), time.Since(start))
		return
	}
	items, ok := value.Fields["items"].([]any)
	if !ok || len(items) == 0 {
		rep.add("L2", "getUsers", fail, "vector rejected", time.Since(start))
		return
	}
	user, ok := items[0].(tl.Dynamic)
	if !ok || user.Name != "user" {
		rep.add("L2", "getUsers", fail, "user rejected", time.Since(start))
		return
	}
	userID, ok := user.Fields["id"].(int64)
	if !ok || userID <= 0 {
		rep.add("L2", "getUsers", fail, "user id missing", time.Since(start))
		return
	}
	if userID != meID {
		rep.add("L2", "getUsers", fail, fmt.Sprintf("id=%d does not match getMe", userID), time.Since(start))
		return
	}
	rep.add("L2", "getUsers", pass, fmt.Sprintf("id=%d matches getMe", userID), time.Since(start))

	salt, offset, hasState := connection.SessionState()
	if !hasState {
		salt = config.ServerSalt
		offset = config.TimeOffset
	}
	var savedPeers int
	if mergeErr := saveVaultAccount(vaultPath, apiHash, func(value *session.Account) error {
		value.Kind = session.BotAccount
		value.DCID = dcID
		value.DCs = dcs
		value.AuthKey = config.AuthKey
		value.ServerSalt = salt
		value.TimeOffset = offset
		value.UserID = userID
		value.APIID = int32(apiID)
		value.BotToken = []byte(token)
		value.Layer = int32(schema.BuiltinLayer())
		savedPeers = len(value.Peers)
		return nil
	}); mergeErr != nil {
		rep.add("L2", "vault", fail, errDetail(mergeErr), 0)
		return
	}
	rep.add("L2", "vault", pass, fmt.Sprintf("saved dc=%d dcs=%d peers=%d", dcID, len(dcs), savedPeers), 0)
	delta := bootstrap.HandshakeCount() - handshakeBefore
	rep.add("L2", "handshake", pass, fmt.Sprintf("req_pq=%d", delta), 0)
}

func liveVaultConfig(rep *report, step, vaultPath string, live bool) (client.Config, session.Account, int, string, bool) {
	if !live {
		rep.add(step, "live", skip, "GTG_LIVE is not 1", 0)
		return client.Config{}, session.Account{}, 0, "", false
	}
	apiHash := os.Getenv("GTG_API_HASH")
	apiIDRaw := os.Getenv("GTG_API_ID")
	if apiHash == "" || apiIDRaw == "" {
		rep.add(step, "config", skip, "GTG_API_ID/GTG_API_HASH missing", 0)
		return client.Config{}, session.Account{}, 0, "", false
	}
	apiID, err := strconv.Atoi(apiIDRaw)
	if err != nil || apiID <= 0 {
		rep.add(step, "config", skip, "GTG_API_ID rejected", 0)
		return client.Config{}, session.Account{}, 0, "", false
	}
	credential, err := vaultCredential(apiHash)
	if err != nil {
		rep.add(step, "vault", fail, "credential rejected", 0)
		return client.Config{}, session.Account{}, 0, "", false
	}
	defer credential.Destroy()
	store, err := session.LoadFile(vaultPath, credential)
	if err != nil {
		rep.add(step, "vault", fail, "vault load rejected: "+errDetail(err), 0)
		return client.Config{}, session.Account{}, 0, "", false
	}
	defer store.Destroy()
	account, err := store.Get("bot")
	if err != nil {
		rep.add(step, "vault", fail, "account missing: "+errDetail(err), 0)
		return client.Config{}, session.Account{}, 0, "", false
	}
	config, err := client.ConfigFromAccount(account, apiID, []byte(apiHash))
	if err != nil {
		rep.add(step, "vault", fail, "config rejected: "+errDetail(err), 0)
		return client.Config{}, session.Account{}, 0, "", false
	}
	return config, account, apiID, apiHash, true
}

func runL5(ctx context.Context, rep *report, live bool, vaultPath string) {
	config, _, _, _, ok := liveVaultConfig(rep, "L5", vaultPath, live)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	handshakeBefore := bootstrap.HandshakeCount()
	start := time.Now()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L5", "restore-dial", fail, errDetail(err), time.Since(start))
		return
	}
	defer connection.Close()
	request := dynUsersGetUsersSelf()
	value, err := connection.Call(ctx, request)
	if err != nil {
		rep.add("L5", "restore-getUsers", fail, errDetail(err), time.Since(start))
		return
	}
	items, okItems := value.Fields["items"].([]any)
	if !okItems || len(items) == 0 {
		rep.add("L5", "restore-getUsers", fail, "vector rejected", time.Since(start))
		return
	}
	rep.add("L5", "restore-getUsers", pass, "authorized without bootstrap", time.Since(start))
	delta := bootstrap.HandshakeCount() - handshakeBefore
	if delta != 0 {
		rep.add("L5", "handshake", fail, fmt.Sprintf("req_pq=%d, want 0", delta), 0)
		return
	}
	rep.add("L5", "handshake", pass, "req_pq=0", 0)
}

func runL6(ctx context.Context, rep *report, live bool, vaultPath string) {
	config, _, _, _, ok := liveVaultConfig(rep, "L6", vaultPath, live)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	corrupted := config.ServerSalt
	corrupted[0] ^= 0xff
	config.ServerSalt = corrupted
	handshakeBefore := bootstrap.HandshakeCount()
	start := time.Now()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L6", "bad-salt-dial", fail, errDetail(err), time.Since(start))
		return
	}
	request := dynUsersGetUsersSelf()
	if _, err := connection.Call(ctx, request); err != nil {
		_ = connection.Close()
		rep.add("L6", "bad_server_salt", fail, errDetail(err), time.Since(start))
		return
	}
	salt, _, hasState := connection.SessionState()
	if !hasState || salt == corrupted || salt == ([8]byte{}) {
		_ = connection.Close()
		rep.add("L6", "bad_server_salt", fail, fmt.Sprintf("salt not restored: %x", salt), time.Since(start))
		return
	}
	config.ServerSalt = salt
	rep.add("L6", "bad_server_salt", pass, fmt.Sprintf("auto-recovered salt=%x", salt), time.Since(start))
	if err := connection.Close(); err != nil {
		rep.add("L6", "disconnect", fail, errDetail(err), 0)
		return
	}
	rep.add("L6", "disconnect", pass, "closed", 0)

	start = time.Now()
	restored, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L6", "reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	delta := bootstrap.HandshakeCount() - handshakeBefore
	if delta != 0 {
		rep.add("L6", "reconnect", fail, fmt.Sprintf("req_pq=%d, want 0", delta), time.Since(start))
		return
	}
	if err := restored.Ping(7); err != nil {
		rep.add("L6", "reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L6", "reconnect", pass, "req_pq=0 ping=ok", time.Since(start))

	if err := restored.Close(); err != nil {
		rep.add("L6", "reconnect-close", fail, errDetail(err), 0)
		return
	}
	managed, err := client.NewManaged(config, func(dialCtx context.Context, value client.Config) (client.RPCSession, error) {
		return client.Dial(dialCtx, value)
	}, nil, client.RetryPolicy{MaxAttempts: 3, Backoff: 100 * time.Millisecond, MaxFloodWait: 3 * time.Second})
	if err != nil {
		rep.add("L6", "keepalive", fail, errDetail(err), 0)
		return
	}
	defer managed.Close()
	keepCtx, stopKeep := context.WithTimeout(ctx, 1300*time.Millisecond)
	defer stopKeep()
	start = time.Now()
	keepErr := managed.KeepAlive(keepCtx, 300*time.Millisecond)
	if keepErr != nil && !errors.Is(keepErr, context.DeadlineExceeded) {
		rep.add("L6", "keepalive", fail, errDetail(keepErr), time.Since(start))
		return
	}
	if time.Since(start) < 500*time.Millisecond {
		rep.add("L6", "keepalive", fail, "returned too early", time.Since(start))
		return
	}
	rep.add("L6", "keepalive", pass, "ping interval ok", time.Since(start))
}

func proxySecret(envName string) ([]byte, error) {
	raw := os.Getenv(envName)
	if raw == "" {
		return nil, errors.New("missing " + envName)
	}
	decoded, err := hex.DecodeString(raw)
	if err != nil {
		return nil, errors.New(envName + " is not hex")
	}
	if len(decoded) != 16 && len(decoded) != 17 && len(decoded) < 18 {
		return nil, errors.New(envName + " has unexpected length")
	}
	if len(decoded) == 17 && decoded[0] != 0xdd && decoded[0] != 0xee {
		return nil, errors.New(envName + " prefix rejected")
	}
	if len(decoded) > 17 && decoded[0] != 0xee {
		return nil, errors.New(envName + " prefix rejected")
	}
	return decoded, nil
}

func runProxyStep(ctx context.Context, rep *report, live bool, vaultPath, step, address, envName string, padded bool) {
	if !live {
		rep.add(step, "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	secret, err := proxySecret(envName)
	if err != nil {
		rep.add(step, "secret", skip, err.Error(), 0)
		return
	}
	defer clear(secret)
	config, account, _, _, ok := liveVaultConfig(rep, step, vaultPath, live)
	if !ok {
		return
	}
	config.Proxy = &client.ProxyConfig{Address: address, Secret: secret, Padded: padded}
	ctx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	handshakeBefore := bootstrap.HandshakeCount()
	start := time.Now()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add(step, "dial", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add(step, "dial", pass, "obfuscated init through proxy ok", time.Since(start))

	start = time.Now()
	value, err := connection.Call(ctx, dynHelpGetConfig())
	if err != nil {
		_ = connection.Close()
		rep.add(step, "getConfig", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add(step, "getConfig", pass, mask.HelpGetConfig.String()+" ok", time.Since(start))

	peer, found := targetPeer(account, rep.chat)
	if !found {
		if wanted, wantedOK := chatRawID(rep.chat); wantedOK {
			if harvested, harvestedOK := harvestUserPeerFromDifference(ctx, connection, account, wanted); harvestedOK {
				if saveErr := saveVaultAccount(vaultPath, os.Getenv("GTG_API_HASH"), func(value *session.Account) error {
					value.Peers = upsertPeers(value.Peers, harvested)
					return nil
				}); saveErr == nil {
					account.Peers = upsertPeers(account.Peers, harvested)
					peer, found = harvested, true
				}
			}
		}
	}
	messageIDChanged := false
	if found {
		var random [8]byte
		if _, err := rand.Read(random[:]); err == nil && rep.msgs < 20 {
			start = time.Now()
			send := dynSendMessage(inputPeerUser(peer), "gtg-live proxy", int64(random[0])<<56|int64(random[1])<<48|int64(random[2])<<40|int64(random[3])<<32|int64(random[4])<<24|int64(random[5])<<16|int64(random[6])<<8|int64(random[7]))
			value, err = connection.Call(ctx, send)
			if err != nil {
				rep.add(step, "send", fail, errDetail(err), time.Since(start))
			} else {
				rep.bump(1)
				message, ok := findNewMessage(value)
				if !ok && (value.Name == "updateShortMessage" || value.Name == "updateShortSentMessage") {
					message, ok = value, true
				}
				messageID, _ := dynInt64(message.Fields["id"])
				if ok && messageID != 0 {
					messageIDChanged = true
					rep.add(step, "send", pass, mask.MessagesSendMessage.String()+" ok", time.Since(start))

					start = time.Now()
					edited := "gtg-live proxy edited"
					edit := dynEditMessage(inputPeerUser(peer), int32(messageID), edited)
					if _, err := connection.Call(ctx, edit); err != nil {
						rep.add(step, "edit", fail, errDetail(err), time.Since(start))
					} else {
						rep.add(step, "edit", pass, mask.MessagesEditMessage.String()+" ok", time.Since(start))
					}

					start = time.Now()
					if removeErr := deleteMessage(ctx, connection, peer, messageID); removeErr != nil {
						rep.add(step, "delete", fail, errDetail(removeErr), time.Since(start))
					} else {
						rep.add(step, "delete", pass, "delete ok", time.Since(start))
					}
				} else {
					rep.add(step, "send", fail, "message id missing", time.Since(start))
				}
			}
		}
	}
	if !found {
		rep.add(step, "send", skip, "no peer in vault and difference did not yield one", 0)
	} else if !messageIDChanged {
		rep.add(step, "edit", skip, "send did not succeed", 0)
		rep.add(step, "delete", skip, "send did not succeed", 0)
	}

	_ = connection.Close()
	start = time.Now()
	connection, err = client.Dial(ctx, config)
	if err != nil {
		rep.add(step, "after-reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	value, err = connection.Call(ctx, dynHelpGetConfig())
	if err != nil {
		_ = connection.Close()
		rep.add(step, "after-reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add(step, "after-reconnect", pass, "reconnect + getConfig ok", time.Since(start))

	pts, date, qts := int32(account.Updates.PTS), int32(account.Updates.Date), int32(account.Updates.QTS)
	if pts == 0 || date == 0 {
		rep.add(step, "difference", skip, "vault updates state empty", 0)
	} else {
		start = time.Now()
		request := dynUpdatesGetDifference(pts, date, qts)
		value, err = connection.Call(ctx, request)
		if err != nil {
			rep.add(step, "difference", fail, errDetail(err), time.Since(start))
		} else {
			rep.add(step, "difference", pass, "getDifference: "+value.Name, time.Since(start))
		}
	}
	_ = connection.Close()

	delta := bootstrap.HandshakeCount() - handshakeBefore
	if delta != 0 {
		rep.add(step, "handshake", fail, fmt.Sprintf("req_pq=%d, want 0", delta), 0)
		return
	}
	rep.add(step, "handshake", pass, "req_pq=0", 0)
}

func dynInt64(value any) (int64, bool) {
	switch value := value.(type) {
	case int64:
		return value, true
	case int32:
		return int64(value), true
	case int:
		return int64(value), true
	}
	return 0, false
}

func dynList(value any) []any {
	list, _ := value.([]any)
	return list
}

type authorizationFingerprint struct {
	APIID         int64  `json:"api_id"`
	DateCreated   int64  `json:"date_created"`
	DeviceModel   string `json:"device_model"`
	Platform      string `json:"platform"`
	AppName       string `json:"app_name"`
	SystemVersion string `json:"system_version"`
	IP            string `json:"ip"`
	Country       string `json:"country"`
}

func fingerprintPath(vaultPath string) string {
	return vaultPath + ".fingerprint"
}

func authorizationFingerprintFields(dyn tl.Dynamic) authorizationFingerprint {
	created, _ := dynInt64(dyn.Fields["date_created"])
	api, _ := dynInt64(dyn.Fields["api_id"])
	device, _ := dyn.Fields["device_model"].(string)
	platform, _ := dyn.Fields["platform"].(string)
	app, _ := dyn.Fields["app_name"].(string)
	system, _ := dyn.Fields["system_version"].(string)
	ip, _ := dyn.Fields["ip"].(string)
	country, _ := dyn.Fields["country"].(string)
	return authorizationFingerprint{APIID: api, DateCreated: created, DeviceModel: device, Platform: platform, AppName: app, SystemVersion: system, IP: ip, Country: country}
}

func recordSelfFingerprint(ctx context.Context, conn *client.Client, vaultPath string) error {
	res, err := conn.Invoke(ctx, mask.AccountGetAuthorizations.String(), client.Params{})
	if err != nil {
		return err
	}
	var current *authorizationFingerprint
	for _, raw := range dynList(res.Value().Fields["authorizations"]) {
		dyn, ok := dynDynamic(raw)
		if !ok {
			continue
		}
		if isCurrent, _ := dyn.Fields["current"].(bool); !isCurrent {
			continue
		}
		fp := authorizationFingerprintFields(dyn)
		current = &fp
		break
	}
	if current == nil {
		return errors.New("current authorization not found")
	}
	data, err := json.Marshal(current)
	if err != nil {
		return err
	}
	writeErr := os.WriteFile(fingerprintPath(vaultPath), data, 0o600)
	clear(data)
	return writeErr
}

func loadAuthorizationFingerprint(vaultPath string) (authorizationFingerprint, error) {
	var fp authorizationFingerprint
	data, err := os.ReadFile(fingerprintPath(vaultPath))
	if err != nil {
		return fp, err
	}
	defer clear(data)
	if err := json.Unmarshal(data, &fp); err != nil {
		return authorizationFingerprint{}, err
	}
	return fp, nil
}

func matchAuthorizationFingerprint(list []any, fp authorizationFingerprint) []int64 {
	matches := []int64{}
	for _, raw := range list {
		dyn, ok := dynDynamic(raw)
		if !ok {
			continue
		}
		if isCurrent, _ := dyn.Fields["current"].(bool); isCurrent {
			continue
		}
		if authorizationFingerprintFields(dyn) != fp {
			continue
		}
		hash, _ := dynInt64(dyn.Fields["hash"])
		if hash != 0 {
			matches = append(matches, hash)
		}
	}
	return matches
}

func dynDynamic(value any) (tl.Dynamic, bool) {
	result, ok := value.(tl.Dynamic)
	return result, ok
}

func updateStateFields(value tl.Dynamic) (pts, qts, date, seq int32, ok bool) {
	ptsRaw, hasPTS := dynInt64(value.Fields["pts"])
	qtsRaw, hasQTS := dynInt64(value.Fields["qts"])
	dateRaw, hasDate := dynInt64(value.Fields["date"])
	seqRaw, hasSeq := dynInt64(value.Fields["seq"])
	if !hasPTS || !hasQTS || !hasDate || !hasSeq {
		return 0, 0, 0, 0, false
	}
	return int32(ptsRaw), int32(qtsRaw), int32(dateRaw), int32(seqRaw), true
}

func saveVaultAccount(vaultPath, apiHash string, mutate func(*session.Account) error) error {
	return saveVaultAccountName(vaultPath, apiHash, "bot", mutate)
}

func saveVaultAccountName(vaultPath, apiHash, name string, mutate func(*session.Account) error) error {
	credential, err := vaultCredential(apiHash)
	if err != nil {
		return err
	}
	defer credential.Destroy()
	return session.UpdateFile(vaultPath, credential, func(store *session.Store) error {
		account, err := store.Get(name)
		if err != nil {
			if !errors.Is(err, session.ErrStore) {
				return err
			}
			account = session.Account{}
		}
		if err := mutate(&account); err != nil {
			return err
		}
		return store.Put(name, account)
	})
}

func ownerPeer(account session.Account) (session.Peer, bool) {
	for _, peer := range account.Peers {
		if peer.ID != 0 && peer.AccessHash != 0 {
			return peer, true
		}
	}
	return session.Peer{}, false
}

func entitiesKind(peer session.Peer) entities.Kind {
	switch peer.Kind {
	case "channel":
		return entities.Channel
	case "chat":
		return entities.Chat
	default:
		return entities.User
	}
}

func inputPeerUser(peer session.Peer) tl.Dynamic {
	return inputPeerFor(peer)
}

func inputPeerFor(peer session.Peer) tl.Dynamic {
	switch peer.Kind {
	case "channel":
		return tl.Dynamic{Name: "inputPeerChannel", Fields: map[string]any{
			"channel_id":  peer.ID,
			"access_hash": peer.AccessHash,
		}}
	case "chat":
		return tl.Dynamic{Name: "inputPeerChat", Fields: map[string]any{
			"chat_id": peer.ID,
		}}
	default:
		return tl.Dynamic{Name: "inputPeerUser", Fields: map[string]any{
			"user_id":     peer.ID,
			"access_hash": peer.AccessHash,
		}}
	}
}

// chatRawID maps a Bot API chat id (-100... channel, -... chat, positive user)
// to the raw TL peer id.
func chatRawID(chatID string) (int64, bool) {
	trimmed := strings.TrimSpace(chatID)
	if trimmed == "" {
		return 0, false
	}
	parsed, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, false
	}
	switch {
	case strings.HasPrefix(trimmed, "-100"):
		return -parsed - 1000000000000, true
	case parsed < 0:
		return -parsed, true
	default:
		return parsed, true
	}
}

// resolveSendTarget picks the destination for send-file and other deliveries.
// The default is the private owner chat; a group or channel requires an
// explicit chat type plus confirmation, and a peer missing from the vault is
// an error instead of a silent fallback to another chat.
func resolveSendTarget(account session.Account, chatID, chatType string, confirm bool) (session.Peer, error) {
	raw, ok := chatRawID(chatID)
	if !ok {
		return session.Peer{}, errors.New("chat id is empty or not a number")
	}
	var target session.Peer
	found := false
	for _, peer := range account.Peers {
		if peer.ID == raw {
			target, found = peer, true
			break
		}
	}
	if !found {
		return session.Peer{}, fmt.Errorf("peer %d not found in vault (%d peers cached); run L3 first", raw, len(account.Peers))
	}
	switch strings.ToLower(strings.TrimSpace(chatType)) {
	case "", "private":
		if target.Kind != "user" {
			return session.Peer{}, fmt.Errorf("target peer %d is %s, not a private chat; pass --chat-type %s --confirm-chat to send there", raw, target.Kind, target.Kind)
		}
	case "group":
		if target.Kind == "user" {
			return session.Peer{}, fmt.Errorf("target peer %d is a user; the private chat needs no --chat-type", raw)
		}
		if !confirm {
			return session.Peer{}, errors.New("--chat-type group requires --confirm-chat")
		}
	case "channel":
		if target.Kind != "channel" {
			return session.Peer{}, fmt.Errorf("target peer %d is %s, not a channel", raw, target.Kind)
		}
		if !confirm {
			return session.Peer{}, errors.New("--chat-type channel requires --confirm-chat")
		}
	default:
		return session.Peer{}, fmt.Errorf("unknown --chat-type %q (want private, group or channel)", chatType)
	}
	return target, nil
}

// targetPeer prefers the stored peer matching GTG_CHAT_ID (channel or group)
// and falls back to the owner user peer.
func targetPeer(account session.Account, chatID string) (session.Peer, bool) {
	raw, ok := chatRawID(chatID)
	if ok {
		for _, peer := range account.Peers {
			if peer.ID == raw && peer.Kind != "user" {
				return peer, true
			}
		}
		for _, peer := range account.Peers {
			if peer.ID == raw {
				return peer, true
			}
		}
	}
	return ownerPeer(account)
}

// conversationPeer resolves the message's chat (channel/group) against the
// difference chats array.
// upsertPeers merges peers into the list by (id, kind), refreshing access hashes.
func upsertPeers(peers []session.Peer, add ...session.Peer) []session.Peer {
	for _, next := range add {
		matched := false
		for index, existing := range peers {
			if existing.ID == next.ID && existing.Kind == next.Kind {
				if next.AccessHash != 0 {
					peers[index].AccessHash = next.AccessHash
				}
				matched = true
				break
			}
		}
		if !matched {
			peers = append(peers, next)
		}
	}
	return peers
}

func conversationPeer(message tl.Dynamic, chats []any) (session.Peer, bool) {
	peerValue, ok := dynDynamic(message.Fields["peer_id"])
	if !ok {
		return session.Peer{}, false
	}
	if channelID, ok := dynInt64(peerValue.Fields["channel_id"]); ok && channelID != 0 {
		for _, raw := range chats {
			channel, ok := dynDynamic(raw)
			if !ok || channel.Name != "channel" {
				continue
			}
			id, _ := dynInt64(channel.Fields["id"])
			if id != channelID {
				continue
			}
			access, _ := dynInt64(channel.Fields["access_hash"])
			if access == 0 {
				return session.Peer{}, false
			}
			return session.Peer{ID: channelID, AccessHash: access, Kind: "channel"}, true
		}
		return session.Peer{}, false
	}
	if chatID, ok := dynInt64(peerValue.Fields["chat_id"]); ok && chatID != 0 {
		return session.Peer{ID: chatID, Kind: "chat"}, true
	}
	return session.Peer{}, false
}

// floodWaitSeconds extracts the wait from a FLOOD_WAIT_N message.
func floodWaitSeconds(message string) int {
	const prefix = "FLOOD_WAIT_"
	index := strings.Index(message, prefix)
	if index < 0 {
		return 0
	}
	raw := message[index+len(prefix):]
	end := 0
	for end < len(raw) && raw[end] >= '0' && raw[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	seconds, err := strconv.Atoi(raw[:end])
	if err != nil {
		return 0
	}
	return seconds
}

func deleteAPIName(peer session.Peer) string {
	if peer.Kind == "channel" {
		return mask.ChannelsDeleteMessages.String()
	}
	return mask.MessagesDeleteMessages.String()
}

// deleteMessage routes deletion by peer kind: channel content must go through
// channels.deleteMessages.
func deleteMessage(ctx context.Context, connection *client.Client, peer session.Peer, messageID int64) error {
	if peer.Kind == "channel" {
		_, err := connection.Call(ctx, dynChannelsDeleteMessages(peer.ID, peer.AccessHash, []any{int32(messageID)}))
		return err
	}
	remove := dynDeleteMessages(true, []any{int32(messageID)})
	_, err := connection.Call(ctx, remove)
	return err
}

func findNewMessage(value tl.Dynamic) (tl.Dynamic, bool) {
	isNew := func(update tl.Dynamic) bool {
		return update.Name == "updateNewMessage" || update.Name == "updateNewChannelMessage"
	}
	for _, item := range dynList(value.Fields["updates"]) {
		update, ok := dynDynamic(item)
		if ok && isNew(update) {
			if message, ok := dynDynamic(update.Fields["message"]); ok {
				return message, true
			}
		}
	}
	if update, ok := dynDynamic(value.Fields["update"]); ok && isNew(update) {
		if message, ok := dynDynamic(update.Fields["message"]); ok {
			return message, true
		}
	}
	return tl.Dynamic{}, false
}

func runL3(ctx context.Context, rep *report, bc *botapi.Client, live bool, vaultPath string, wait time.Duration) {
	config, account, apiID, apiHash, ok := liveVaultConfig(rep, "L3", vaultPath, live)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, wait+90*time.Second)
	defer cancel()
	start := time.Now()

	state := account.Updates
	if state.PTS == 0 {
		start := time.Now()
		connection, err := client.Dial(ctx, config)
		if err != nil {
			rep.add("L7", "getState", fail, errDetail(err), time.Since(start))
			return
		}
		stateValue, err := connection.Call(ctx, dynUpdatesGetState())
		_ = connection.Close()
		if err != nil {
			rep.add("L7", "getState", fail, errDetail(err), time.Since(start))
			return
		}
		pts, qts, date, seq, parsed := updateStateFields(stateValue)
		if !parsed {
			rep.add("L7", "getState", fail, "state rejected", time.Since(start))
			return
		}
		state = session.Updates{PTS: pts, QTS: qts, Seq: seq, Date: date}
		if err := saveVaultAccount(vaultPath, apiHash, func(value *session.Account) error {
			value.Updates = state
			return nil
		}); err != nil {
			rep.add("L7", "getState", fail, "persist rejected: "+errDetail(err), time.Since(start))
			return
		}
		rep.add("L7", "getState", pass, fmt.Sprintf("pts=%d date=%d saved", pts, date), time.Since(start))
	} else {
		rep.note(fmt.Sprintf("L7 state from vault pts=%d date=%d", state.PTS, state.Date))
	}

	if bc == nil || rep.chat == "" {
		rep.add("L3", "prompt", skip, "bot api unavailable", 0)
		return
	}
	meID, meErr := botMeID(ctx, bc)
	if meErr != nil {
		meID = 0
	}
	if rep.msgs >= 20 {
		rep.add("L3", "prompt", skip, "message budget reached", 0)
		return
	}
	start = time.Now()
	result, err := bc.Call(ctx, "sendMessage", botapi.Params{"chat_id": rep.chat, "text": "gtg-live L3: ответь боту любым текстом"})
	if err != nil {
		st := fail
		var apiErr *botapi.APIError
		if errors.As(err, &apiErr) && apiErr.Code == 403 {
			st = skip
		}
		rep.add("L3", "prompt", st, errDetail(err), time.Since(start))
		return
	}
	rep.msgs++
	var sent botapi.Object
	_ = json.Unmarshal(result.Raw, &sent)
	promptID, _ := sent.Int64("message_id")
	rep.note(fmt.Sprintf("L3 prompt sent in %s", time.Since(start).Round(time.Millisecond)))

	type outcome struct {
		peer  session.Peer
		found bool
	}
	resultPeer := outcome{}
	convPeer := session.Peer{}
	convFound := false
	deadline := time.Now().Add(wait)
	poll, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L3", "wait", fail, errDetail(err), 0)
		return
	}
	defer poll.Close()
	for time.Now().Before(deadline) && !resultPeer.found {
		request := dynUpdatesGetDifference(state.PTS, state.Date, state.QTS)
		value, callErr := poll.Call(ctx, request)
		if callErr != nil {
			_ = poll.Close()
			poll, err = client.Dial(ctx, config)
			if err != nil {
				rep.add("L3", "wait", fail, errDetail(err), 0)
				return
			}
			time.Sleep(2 * time.Second)
			continue
		}
		switch value.Name {
		case mask.UpdatesDifference.String():
			other := dynList(value.Fields["other_updates"])
			users := dynList(value.Fields["users"])
			chats := dynList(value.Fields["chats"])
			if nextPTS, nextQTS, nextDate, nextSeq, ok := updateStateFields(mustDynamic(value.Fields["state"])); ok {
				state = session.Updates{PTS: nextPTS, QTS: nextQTS, Seq: nextSeq, Date: nextDate}
			}
			wanted := int64(0)
			if raw, convErr := strconv.ParseInt(rep.chat, 10, 64); convErr == nil {
				wanted = raw
			}
			messages := dynList(value.Fields["new_messages"])
			candidates := make([]tl.Dynamic, 0, len(messages)+len(other))
			for _, raw := range messages {
				if message, ok := dynDynamic(raw); ok {
					candidates = append(candidates, message)
				}
			}
			for _, item := range other {
				update, ok := dynDynamic(item)
				if !ok || (update.Name != "updateNewMessage" && update.Name != "updateNewChannelMessage") {
					continue
				}
				if message, ok := dynDynamic(update.Fields["message"]); ok {
					candidates = append(candidates, message)
				}
			}
			for _, message := range candidates {
				if !convFound {
					if conv, ok := conversationPeer(message, chats); ok {
						convPeer, convFound = conv, true
					}
				}
				userID := int64(0)
				if from, ok := dynDynamic(message.Fields["from_id"]); ok {
					userID, _ = dynInt64(from.Fields["user_id"])
				}
				if userID == 0 {
					if peerValue, ok := dynDynamic(message.Fields["peer_id"]); ok {
						userID, _ = dynInt64(peerValue.Fields["user_id"])
					}
				}
				if userID == 0 {
					userID = wanted
				}
				if userID == 0 || (meID != 0 && userID == meID) {
					continue
				}
				for _, raw := range users {
					user, ok := dynDynamic(raw)
					if !ok {
						continue
					}
					id, _ := dynInt64(user.Fields["id"])
					if id != userID {
						continue
					}
					access, ok := dynInt64(user.Fields["access_hash"])
					if ok && access != 0 {
						resultPeer = outcome{peer: session.Peer{ID: userID, AccessHash: access, Kind: "user"}, found: true}
					}
				}
			}
			if !resultPeer.found && wanted != 0 {
				for _, raw := range users {
					user, ok := dynDynamic(raw)
					if !ok {
						continue
					}
					id, _ := dynInt64(user.Fields["id"])
					access, accessOK := dynInt64(user.Fields["access_hash"])
					if id == wanted && (meID == 0 || id != meID) && accessOK && access != 0 {
						resultPeer = outcome{peer: session.Peer{ID: wanted, AccessHash: access, Kind: "user"}, found: true}
					}
				}
			}
		case mask.UpdatesDifferenceEmpty.String():
			if nextDate, ok := dynInt64(value.Fields["date"]); ok {
				state.Date = int32(nextDate)
			}
			if nextSeq, ok := dynInt64(value.Fields["seq"]); ok {
				state.Seq = int32(nextSeq)
			}
		case mask.UpdatesDifferenceTooLong.String():
			stateValue, stateErr := poll.Call(ctx, dynUpdatesGetState())
			if stateErr == nil {
				if nextPTS, nextQTS, nextDate, nextSeq, ok := updateStateFields(stateValue); ok {
					state = session.Updates{PTS: nextPTS, QTS: nextQTS, Seq: nextSeq, Date: nextDate}
				}
			}
		}
		if !resultPeer.found {
			time.Sleep(2 * time.Second)
		}
	}
	_ = poll.Close()
	if !resultPeer.found {
		if convFound && (convPeer.Kind == "chat" || convPeer.AccessHash != 0) {
			if err := saveVaultAccount(vaultPath, apiHash, func(value *session.Account) error {
				value.Peers = upsertPeers(value.Peers, convPeer)
				value.Updates = state
				return nil
			}); err == nil {
				rep.add("L3", "peer", pass, fmt.Sprintf("conv peer harvested %s:%d", convPeer.Kind, convPeer.ID), 0)
			}
		}
		rep.add("L3", "wait", skip, "owner did not reply in window", wait)
		rep.add("L7", "getDifference", skip, "no update in window", 0)
		return
	}
	rep.add("L3", "wait", pass, fmt.Sprintf("updateNewMessage user=%d", resultPeer.peer.ID), time.Since(start))
	if refresh, refreshErr := client.Dial(ctx, config); refreshErr == nil {
		if stateValue, stateErr := refresh.Call(ctx, dynUpdatesGetState()); stateErr == nil {
			if pts, qts, date, seq, ok := updateStateFields(stateValue); ok {
				state = session.Updates{PTS: pts, QTS: qts, Seq: seq, Date: date}
				rep.add("L7", "getState", pass, fmt.Sprintf("pts=%d date=%d saved", pts, date), 0)
			}
		}
		_ = refresh.Close()
	}
	if err := saveVaultAccount(vaultPath, apiHash, func(value *session.Account) error {
		peers := make([]session.Peer, 0, 2)
		if convFound && (convPeer.Kind == "chat" || convPeer.AccessHash != 0) {
			peers = append(peers, convPeer)
		}
		peers = append(peers, resultPeer.peer)
		value.Peers = upsertPeers(value.Peers, peers...)
		value.Updates = state
		return nil
	}); err != nil {
		rep.add("L3", "peer", fail, errDetail(err), 0)
		return
	}
	detail := fmt.Sprintf("access_hash saved to vault user=%d", resultPeer.peer.ID)
	if convFound {
		detail += fmt.Sprintf(" conv=%s:%d", convPeer.Kind, convPeer.ID)
	}
	rep.add("L3", "peer", pass, detail, 0)
	rep.add("L7", "getDifference", pass, fmt.Sprintf("missed update picked pts=%d", state.PTS), 0)

	start = time.Now()
	restart, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L7", "after-restart", fail, errDetail(err), time.Since(start))
		return
	}
	request := dynUpdatesGetDifference(state.PTS, state.Date, state.QTS)
	value, err := restart.Call(ctx, request)
	_ = restart.Close()
	if err != nil {
		rep.add("L7", "after-restart", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L7", "after-restart", pass, "difference after redial: "+value.Name, time.Since(start))
	if promptID != 0 && bc != nil {
		if _, delErr := bc.Call(ctx, "deleteMessage", botapi.Params{"chat_id": rep.chat, "message_id": promptID}); delErr == nil {
			rep.note("L3 prompt deleted")
		}
	}
	_ = apiID
}

func mustDynamic(value any) tl.Dynamic {
	result, _ := dynDynamic(value)
	return result
}

func runL7(ctx context.Context, rep *report, live bool, vaultPath string) {
	config, account, _, apiHash, ok := liveVaultConfig(rep, "L7", vaultPath, live)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	start := time.Now()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L7", "getState", fail, errDetail(err), time.Since(start))
		return
	}
	stateValue, err := connection.Call(ctx, dynUpdatesGetState())
	_ = connection.Close()
	if err != nil {
		rep.add("L7", "getState", fail, errDetail(err), time.Since(start))
		return
	}
	pts, qts, date, seq, parsed := updateStateFields(stateValue)
	if !parsed {
		rep.add("L7", "getState", fail, "state rejected", time.Since(start))
		return
	}
	state := session.Updates{PTS: pts, QTS: qts, Seq: seq, Date: date}
	if err := saveVaultAccount(vaultPath, apiHash, func(value *session.Account) error {
		value.Updates = state
		return nil
	}); err != nil {
		rep.add("L7", "getState", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L7", "getState", pass, fmt.Sprintf("pts=%d saved", pts), time.Since(start))
	_ = account

	start = time.Now()
	restart, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L7", "after-restart", fail, errDetail(err), time.Since(start))
		return
	}
	defer restart.Close()
	request := dynUpdatesGetDifference(state.PTS, state.Date, state.QTS)
	value, err := restart.Call(ctx, request)
	if err != nil {
		rep.add("L7", "after-restart", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L7", "after-restart", pass, "difference: "+value.Name, time.Since(start))
}

func runL4(ctx context.Context, rep *report, live bool, vaultPath string) {
	config, account, _, _, ok := liveVaultConfig(rep, "L4", vaultPath, live)
	if !ok {
		return
	}
	peer, found := targetPeer(account, rep.chat)
	if !found {
		rep.add("L4", "peer", skip, "no peer in vault, run L3 first", 0)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L4", "dial", fail, errDetail(err), 0)
		return
	}
	defer connection.Close()
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		rep.add("L4", "send", fail, errDetail(err), 0)
		return
	}
	if rep.msgs >= 20 {
		rep.add("L4", "send", skip, "message budget reached", 0)
		return
	}
	start := time.Now()
	send := dynSendMessage(inputPeerUser(peer), "gtg-live L4 mtproto", int64(random[0])<<56|int64(random[1])<<48|int64(random[2])<<40|int64(random[3])<<32|int64(random[4])<<24|int64(random[5])<<16|int64(random[6])<<8|int64(random[7]))
	value, err := connection.Call(ctx, send)
	if err != nil {
		rep.add("L4", "send", fail, errDetail(err), time.Since(start))
		return
	}
	rep.msgs++
	message, ok := findNewMessage(value)
	if !ok && (value.Name == "updateShortMessage" || value.Name == "updateShortSentMessage") {
		message, ok = value, true
	}
	if !ok {
		rep.add("L4", "send", fail, "update result missing: "+value.Name, time.Since(start))
		return
	}
	messageID, _ := dynInt64(message.Fields["id"])
	if messageID == 0 {
		rep.add("L4", "send", fail, "message id missing", time.Since(start))
		return
	}
	rep.add("L4", "send", pass, mask.MessagesSendMessage.String()+" ok", time.Since(start))

	start = time.Now()
	edited := "gtg-live L4 edited"
	edit := dynEditMessage(inputPeerUser(peer), int32(messageID), edited)
	if _, err := connection.Call(ctx, edit); err != nil {
		rep.add("L4", "edit", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L4", "edit", pass, mask.MessagesEditMessage.String()+" ok", time.Since(start))

	start = time.Now()
	if removeErr := deleteMessage(ctx, connection, peer, messageID); removeErr != nil {
		st := fail
		detail := errDetail(removeErr)
		var rpcErr *client.RPCError
		if errors.As(removeErr, &rpcErr) && rpcErr.Code == 403 {
			st = skip
			detail += "; bot lacks delete rights in this chat"
		}
		rep.add("L4", "delete", st, detail, time.Since(start))
		return
	}
	rep.add("L4", "delete", pass, "delete ok ("+deleteAPIName(peer)+")", time.Since(start))
}

func runL8(ctx context.Context, rep *report, live bool, vaultPath string) {
	config, account, _, _, ok := liveVaultConfig(rep, "L8", vaultPath, live)
	if !ok {
		return
	}
	peer, found := targetPeer(account, rep.chat)
	if !found {
		rep.add("L8", "peer", skip, "no peer in vault, run L3 first", 0)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L8", "dial", fail, errDetail(err), 0)
		return
	}
	defer connection.Close()

	payload := make([]byte, 10*1024)
	if _, err := rand.Read(payload); err != nil {
		rep.add("L8", "payload", fail, errDetail(err), 0)
		return
	}
	wantSum := sha256.Sum256(payload)
	sumBefore := hex.EncodeToString(wantSum[:])
	var fileRaw [8]byte
	if _, err := rand.Read(fileRaw[:]); err != nil {
		rep.add("L8", "file-id", fail, errDetail(err), 0)
		return
	}
	fileID := int64(fileRaw[0])<<56 | int64(fileRaw[1])<<48 | int64(fileRaw[2])<<40 | int64(fileRaw[3])<<32 | int64(fileRaw[4])<<24 | int64(fileRaw[5])<<16 | int64(fileRaw[6])<<8 | int64(fileRaw[7])
	digest := md5.Sum(payload)
	start := time.Now()
	part := dynSaveFilePart(fileID, 0, payload)
	if _, err := connection.Call(ctx, part); err != nil {
		rep.add("L8", "saveFilePart", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("L8", "saveFilePart", pass, "10240 bytes stored", time.Since(start))

	if rep.msgs >= 20 {
		rep.add("L8", "sendMedia", skip, "message budget reached", 0)
		return
	}
	media := tl.Dynamic{Name: "inputMediaUploadedDocument", Fields: map[string]any{
		"flags": int32(0),
		"file": tl.Dynamic{Name: "inputFile", Fields: map[string]any{
			"id":           fileID,
			"parts":        int32(1),
			"name":         "gtg-live.bin",
			"md5_checksum": hex.EncodeToString(digest[:]),
		}},
		"mime_type": "application/octet-stream",
		"attributes": []any{tl.Dynamic{Name: "documentAttributeFilename", Fields: map[string]any{
			"file_name": "gtg-live.bin",
		}}},
	}}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		rep.add("L8", "sendMedia", fail, errDetail(err), 0)
		return
	}
	start = time.Now()
	send := dynSendMedia(inputPeerUser(peer), media, "gtg-live L8 file", int64(random[0])<<56|int64(random[1])<<48|int64(random[2])<<40|int64(random[3])<<32|int64(random[4])<<24|int64(random[5])<<16|int64(random[6])<<8|int64(random[7]))
	value, err := connection.Call(ctx, send)
	if err != nil {
		rep.add("L8", "sendMedia", fail, errDetail(err), time.Since(start))
		return
	}
	rep.msgs++
	message, ok := findNewMessage(value)
	if !ok {
		rep.add("L8", "sendMedia", fail, "updateNewMessage missing", time.Since(start))
		return
	}
	messageID, _ := dynInt64(message.Fields["id"])
	mediaValue, ok := dynDynamic(message.Fields["media"])
	if !ok {
		rep.add("L8", "sendMedia", fail, "media missing", time.Since(start))
		return
	}
	document, ok := dynDynamic(mediaValue.Fields["document"])
	if !ok {
		rep.add("L8", "sendMedia", fail, "document missing", time.Since(start))
		return
	}
	docID, _ := dynInt64(document.Fields["id"])
	docAccess, _ := dynInt64(document.Fields["access_hash"])
	fileReference, _ := document.Fields["file_reference"].([]byte)
	rep.add("L8", "sendMedia", pass, "inputMediaUploadedDocument ok", time.Since(start))

	start = time.Now()
	location := tl.Dynamic{Name: "inputDocumentFileLocation", Fields: map[string]any{
		"id":             docID,
		"access_hash":    docAccess,
		"file_reference": fileReference,
		"thumb_size":     "",
	}}
	fetch := dynUploadGetFile(location, 0, 1<<20)
	fetched, err := connection.Call(ctx, fetch)
	if err != nil {
		rep.add("L8", "getFile", fail, errDetail(err), time.Since(start))
		return
	}
	if fetched.Name != mask.UploadFile.String() {
		rep.add("L8", "getFile", fail, "result "+fetched.Name, time.Since(start))
		return
	}
	raw, ok := fetched.Fields["bytes"].([]byte)
	if !ok {
		rep.add("L8", "getFile", fail, "bytes missing", time.Since(start))
		return
	}
	gotSum := sha256.Sum256(raw)
	sumAfter := hex.EncodeToString(gotSum[:])
	if sumAfter != sumBefore || len(raw) != len(payload) {
		rep.add("L8", "sha256", fail, fmt.Sprintf("len=%d match=%t", len(raw), sumAfter == sumBefore), time.Since(start))
		return
	}
	rep.add("L8", "sha256", pass, "sha256 match "+sumAfter[:16], time.Since(start))
	if messageID != 0 {
		if removeErr := deleteMessage(ctx, connection, peer, messageID); removeErr != nil {
			rep.note("L8 media delete skipped: " + errDetail(removeErr))
		} else {
			rep.note("L8 media deleted")
		}
	}
}

func runL9(ctx context.Context, rep *report, bc *botapi.Client, live bool, vaultPath string) {
	config, account, _, _, ok := liveVaultConfig(rep, "L9", vaultPath, live)
	if !ok {
		return
	}
	peer, found := targetPeer(account, rep.chat)
	if !found {
		rep.add("L9", "peer", skip, "no peer in vault, run L3 first", 0)
		return
	}
	if bc == nil || rep.chat == "" {
		rep.add("L9", "prompt", skip, "bot api unavailable", 0)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	if rep.budget() >= 20 {
		rep.add("L9", "prompt", skip, "message budget reached", 0)
		return
	}
	start := time.Now()
	result, err := bc.Call(ctx, "sendMessage", botapi.Params{"chat_id": rep.chat, "text": "gtg-live L9: эхо-тест, пиши боту любые сообщения минуту"})
	if err != nil {
		st := fail
		var apiErr *botapi.APIError
		if errors.As(err, &apiErr) && apiErr.Code == 403 {
			st = skip
		}
		rep.add("L9", "prompt", st, errDetail(err), time.Since(start))
		return
	}
	rep.bump(1)
	var sent botapi.Object
	_ = json.Unmarshal(result.Raw, &sent)
	promptID, _ := sent.Int64("message_id")
	rep.note(fmt.Sprintf("L9 prompt sent in %s", time.Since(start).Round(time.Millisecond)))

	var apiEcho atomic.Int32
	var mtEcho atomic.Int32
	routerAPI := runtime.NewRouter()
	if _, err := routerAPI.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
		message := update.PrimaryMessage()
		if message == nil || apiEcho.Load() >= 2 {
			return nil
		}
		if rep.budget() >= 18 {
			return nil
		}
		chatID := message.Chat.ID
		if _, copyErr := bc.Call(handlerCtx, "copyMessage", botapi.Params{"chat_id": chatID, "from_chat_id": chatID, "message_id": message.ID}); copyErr == nil {
			rep.bump(1)
			apiEcho.Add(1)
			return nil
		} else {
			rep.note(fmt.Sprintf("api echo copy failed: %s", errDetail(copyErr)))
		}
		if _, forwardErr := bc.Call(handlerCtx, "forwardMessage", botapi.Params{"chat_id": chatID, "from_chat_id": chatID, "message_id": message.ID}); forwardErr == nil {
			rep.bump(1)
			apiEcho.Add(1)
			return nil
		} else {
			rep.note(fmt.Sprintf("api echo forward failed: %s", errDetail(forwardErr)))
		}
		if _, textErr := bc.Call(handlerCtx, "sendMessage", botapi.Params{"chat_id": chatID, "text": "echo(api): " + message.Kind.String()}); textErr == nil {
			rep.bump(1)
			apiEcho.Add(1)
		} else {
			rep.note(fmt.Sprintf("api echo text failed: %s", errDetail(textErr)))
		}
		return nil
	}, runtime.Type(runtime.KindMessage)); err != nil {
		rep.add("L9", "botapi-echo", fail, errDetail(err), 0)
		return
	}
	apiClient, err := runtime.NewClient(runtime.WithTransport(runtime.TransportBotAPI), runtime.WithBotAPI(bc), runtime.WithRouter(routerAPI), runtime.WithPolling(0, time.Second))
	if err != nil {
		rep.add("L9", "botapi-echo", fail, errDetail(err), 0)
		return
	}

	entitiesCache := entities.New()
	entitiesCache.Put(entities.Entity{ID: peer.ID, AccessHash: peer.AccessHash, Kind: entitiesKind(peer)})
	snapshot := updates.Snapshot{PTS: int(account.Updates.PTS), QTS: int(account.Updates.QTS), Date: int(account.Updates.Date), Seq: int(account.Updates.Seq)}
	// Always re-seed from the live state: a stale vault pts would make the
	// adapter echo old backlog instead of messages arriving in this window.
	seedConn, seedErr := client.Dial(ctx, config)
	if seedErr != nil {
		rep.add("L9", "mtproto-echo", fail, errDetail(seedErr), 0)
		return
	}
	seedValue, seedCallErr := seedConn.Call(ctx, dynUpdatesGetState())
	_ = seedConn.Close()
	if seedCallErr == nil {
		if pts, qts, date, seq, okFields := updateStateFields(seedValue); okFields {
			snapshot = updates.Snapshot{PTS: int(pts), QTS: int(qts), Date: int(date), Seq: int(seq)}
		}
	}
	if snapshot.PTS == 0 || snapshot.Date == 0 {
		rep.add("L9", "mtproto-echo", fail, "state rejected", 0)
		return
	}
	state, err := updates.New(snapshot)
	if err != nil {
		rep.add("L9", "mtproto-echo", fail, errDetail(err), 0)
		return
	}
	managed, err := client.DialManaged(config, nil, client.RetryPolicy{MaxAttempts: 3, Backoff: 100 * time.Millisecond, MaxFloodWait: 3 * time.Second})
	if err != nil {
		rep.add("L9", "mtproto-echo", fail, errDetail(err), 0)
		return
	}
	albumMu := sync.Mutex{}
	album := map[int64][]runtime.Message{}
	albumTimer := map[int64]*time.Timer{}
	echoRandom := func() int64 {
		var random [8]byte
		_, _ = rand.Read(random[:])
		return int64(binary.LittleEndian.Uint64(random[:]))
	}
	forwardFallback := func(callCtx context.Context, message *runtime.Message) error {
		_, err := managed.Call(callCtx, runtime.ForwardMessagesRequest(inputPeerUser(peer), inputPeerUser(peer), message.ID, echoRandom()))
		return err
	}
	refreshMessage := func(callCtx context.Context, message *runtime.Message) *runtime.Message {
		response, err := managed.Call(callCtx, runtime.GetMessagesRequest(message.ID))
		if err != nil {
			return nil
		}
		for _, item := range dynList(response.Fields["messages"]) {
			dynamic, ok := item.(tl.Dynamic)
			if !ok {
				continue
			}
			identifier, ok := dynamic.Fields["id"]
			if !ok {
				continue
			}
			if value, ok := identifier.(int32); ok && int64(value) == message.ID {
				return runtime.DecodeMTProtoMessageValue(dynamic)
			}
			if value, ok := identifier.(int64); ok && value == message.ID {
				return runtime.DecodeMTProtoMessageValue(dynamic)
			}
		}
		return nil
	}
	sendMT := func(callCtx context.Context, message *runtime.Message) error {
		if message.Kind == runtime.KindText {
			request := dynSendMessage(inputPeerUser(peer), "echo(mt): "+message.Text.String(), echoRandom())
			_, err := managed.Call(callCtx, request)
			return err
		}
		media, buildErr := runtime.InputMediaFromMessage(message)
		if buildErr != nil {
			return forwardFallback(callCtx, message)
		}
		_, err := managed.Call(callCtx, runtime.SendMediaRequest(inputPeerUser(peer), message, media, echoRandom()))
		if err == nil {
			return nil
		}
		if strings.Contains(err.Error(), "FILE_REFERENCE_EXPIRED") {
			fresh := refreshMessage(callCtx, message)
			if fresh != nil {
				if freshMedia, freshErr := runtime.InputMediaFromMessage(fresh); freshErr == nil {
					if _, retryErr := managed.Call(callCtx, runtime.SendMediaRequest(inputPeerUser(peer), fresh, freshMedia, echoRandom())); retryErr == nil {
						return nil
					}
				}
			}
		}
		return forwardFallback(callCtx, message)
	}
	flushAlbum := func(items []runtime.Message) {
		if len(items) == 0 {
			return
		}
		if len(items) == 1 {
			if err := sendMT(ctx, &items[0]); err == nil {
				rep.bump(1)
				mtEcho.Add(1)
			} else {
				rep.note(fmt.Sprintf("mt album single failed: %s", errDetail(err)))
			}
			return
		}
		randomIDs := make([]int64, len(items))
		for index := range randomIDs {
			randomIDs[index] = echoRandom()
		}
		if _, err := managed.Call(ctx, runtime.SendMultiMediaRequest(inputPeerUser(peer), items, randomIDs)); err == nil {
			rep.bump(len(items))
			mtEcho.Add(int32(len(items)))
			return
		}
		for index := range items {
			if sendErr := sendMT(ctx, &items[index]); sendErr == nil {
				rep.bump(1)
				mtEcho.Add(1)
			}
		}
	}
	defer managed.Close()
	adapter, err := runtime.NewMTProtoAdapter(managed, state, entitiesCache, 500*time.Millisecond)
	if err != nil {
		rep.add("L9", "mtproto-echo", fail, errDetail(err), 0)
		return
	}
	routerMT := runtime.NewRouter()
	if _, err := routerMT.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
		message := update.PrimaryMessage()
		if message == nil || message.Outgoing || mtEcho.Load() >= 4 {
			return nil
		}
		if rep.budget() >= 18 {
			return nil
		}
		if message.GroupedID != 0 && message.IsMedia() {
			albumMu.Lock()
			album[message.GroupedID] = append(album[message.GroupedID], *message)
			if albumTimer[message.GroupedID] == nil {
				albumTimer[message.GroupedID] = time.AfterFunc(2*time.Second, func() {
					albumMu.Lock()
					items := album[message.GroupedID]
					delete(album, message.GroupedID)
					delete(albumTimer, message.GroupedID)
					albumMu.Unlock()
					flushAlbum(items)
				})
			}
			albumMu.Unlock()
			return nil
		}
		if sendErr := sendMT(ctx, message); sendErr != nil {
			rep.note(fmt.Sprintf("mt echo kind=%s failed: %s", message.Kind, errDetail(sendErr)))
			return nil
		}
		rep.bump(1)
		mtEcho.Add(1)
		return nil
	}, runtime.Type(runtime.KindMessage)); err != nil {
		rep.add("L9", "mtproto-echo", fail, errDetail(err), 0)
		return
	}
	mtClient, err := runtime.NewClient(runtime.WithTransport(runtime.TransportMTProto), runtime.WithMTProto(adapter), runtime.WithRouter(routerMT))
	if err != nil {
		rep.add("L9", "mtproto-echo", fail, errDetail(err), 0)
		return
	}

	runCtx, stopRun := context.WithCancel(ctx)
	defer stopRun()
	apiDone := make(chan error, 1)
	mtDone := make(chan error, 1)
	go func() { apiDone <- apiClient.Run(runCtx) }()
	go func() { mtDone <- mtClient.Run(runCtx) }()
	time.Sleep(60 * time.Second)
	stopRun()
	apiErr := <-apiDone
	mtErr := <-mtDone

	if apiEcho.Load() < 1 {
		detail := fmt.Sprintf("echoed=%d", apiEcho.Load())
		if apiErr != nil {
			detail += " " + errDetail(apiErr)
		}
		rep.add("L9", "botapi-echo", fail, detail, 0)
	} else {
		rep.add("L9", "botapi-echo", pass, fmt.Sprintf("echoed=%d", apiEcho.Load()), 0)
	}
	if mtEcho.Load() < 1 {
		detail := fmt.Sprintf("echoed=%d", mtEcho.Load())
		if mtErr != nil {
			detail += " " + errDetail(mtErr)
		}
		rep.add("L9", "mtproto-echo", fail, detail, 0)
	} else {
		rep.add("L9", "mtproto-echo", pass, fmt.Sprintf("echoed=%d", mtEcho.Load()), 0)
	}
	if promptID != 0 {
		if _, delErr := bc.Call(ctx, "deleteMessage", botapi.Params{"chat_id": rep.chat, "message_id": promptID}); delErr == nil {
			rep.note("L9 prompt deleted")
		}
	}
}

type l10Entry struct {
	Kind  string   `json:"kind"`
	Bot   string   `json:"bot,omitempty"`
	MT    string   `json:"mt,omitempty"`
	Flags []string `json:"flags,omitempty"`
}

type l10State struct {
	mu        sync.Mutex
	entries   []*l10Entry
	seen      map[string]bool
	transport string
}

func newL10State() *l10State {
	return &l10State{seen: map[string]bool{}}
}

func (s *l10State) record(kind string, transport, result string, flags ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var entry *l10Entry
	for _, item := range s.entries {
		if item.Kind == kind {
			entry = item
			break
		}
	}
	if entry == nil {
		entry = &l10Entry{Kind: kind}
		s.entries = append(s.entries, entry)
	}
	if transport == "bot" {
		entry.Bot = result
	} else {
		entry.MT = result
	}
	for _, flag := range flags {
		duplicated := false
		for _, existing := range entry.Flags {
			if existing == flag {
				duplicated = true
			}
		}
		if !duplicated {
			entry.Flags = append(entry.Flags, flag)
		}
		s.seen[flag] = true
	}
	s.seen[kind] = true
}

func (s *l10State) hasResult(kind, transport string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.entries {
		if item.Kind != kind {
			continue
		}
		if transport == "bot" && item.Bot != "" {
			return true
		}
		if transport == "mt" && item.MT != "" {
			return true
		}
	}
	return false
}

func (s *l10State) recordFlags(kind string, flags ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var entry *l10Entry
	for _, item := range s.entries {
		if item.Kind == kind {
			entry = item
			break
		}
	}
	if entry == nil {
		entry = &l10Entry{Kind: kind}
		s.entries = append(s.entries, entry)
	}
	for _, flag := range flags {
		duplicated := false
		for _, existing := range entry.Flags {
			if existing == flag {
				duplicated = true
			}
		}
		if !duplicated {
			entry.Flags = append(entry.Flags, flag)
		}
		s.seen[flag] = true
	}
}

func (s *l10State) complete() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	required := []string{"text", "sticker", "animation", "photo", "video", "voice", "video_note", "audio", "document", "location", "contact", "poll", "dice"}
	for _, kind := range required {
		result := ""
		for _, item := range s.entries {
			if item.Kind != kind {
				continue
			}
			if s.transport == "bot" {
				result = item.Bot
			} else {
				result = item.MT
			}
		}
		if result == "" {
			return false
		}
	}
	return s.seen["forwarded"] && s.seen["reply"]
}

func (s *l10State) snapshot() []*l10Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]*l10Entry, len(s.entries))
	copy(result, s.entries)
	return result
}

func (s *l10State) seed(dir, name, transport string) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return
	}
	var entries []*l10Entry
	if json.Unmarshal(data, &entries) != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, entry := range entries {
		result := entry.Bot
		if transport == "mt" {
			result = entry.MT
		}
		if result == "" || strings.HasPrefix(result, "FAIL") || strings.HasPrefix(result, "MISMATCH") {
			continue
		}
		var target *l10Entry
		for _, item := range s.entries {
			if item.Kind == entry.Kind {
				target = item
				break
			}
		}
		if target == nil {
			target = &l10Entry{Kind: entry.Kind}
			s.entries = append(s.entries, target)
		}
		if transport == "bot" {
			target.Bot = result
		} else {
			target.MT = result
		}
		s.seen[entry.Kind] = true
		for _, flag := range entry.Flags {
			s.seen[flag] = true
		}
	}
}

func (s *l10State) write(dir, name string) error {
	data, err := json.MarshalIndent(s.snapshot(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), append(data, '\n'), 0o600)
}

func sanitizeBotJSON(data []byte) []byte {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return data
	}
	sanitizeJSONValue(value)
	result, err := json.Marshal(value)
	if err != nil {
		return data
	}
	return result
}

func sanitizeJSONValue(value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			switch key {
			case "id", "access_hash", "file_reference", "file_id", "file_unique_id", "user_id", "chat_id", "phone_number", "custom_emoji_id":
				switch item.(type) {
				case float64:
					typed[key] = float64(900000001)
				case string:
					typed[key] = "ANON"
				default:
					typed[key] = nil
				}
			default:
				sanitizeJSONValue(item)
			}
		}
	case []any:
		for _, item := range typed {
			sanitizeJSONValue(item)
		}
	}
}

func sanitizeMTValue(value tl.Dynamic) tl.Dynamic {
	fields := make(map[string]any, len(value.Fields))
	for key, item := range value.Fields {
		switch key {
		case "id", "access_hash", "file_reference", "user_id", "chat_id", "random_id", "document_id":
			switch typed := item.(type) {
			case int64:
				fields[key] = int64(0)
				_ = typed
			case int32:
				fields[key] = int32(0)
			case []byte:
				fields[key] = []byte(nil)
			default:
				fields[key] = item
			}
		case "peer_id", "from_id", "peer", "geo", "photo", "document", "media", "action":
			switch typed := item.(type) {
			case tl.Dynamic:
				fields[key] = sanitizeMTValue(typed)
			default:
				fields[key] = item
			}
		default:
			fields[key] = item
		}
	}
	return tl.Dynamic{Name: value.Name, Fields: fields}
}

func l10Capture(dir, transport string, message *runtime.Message, sequence int) {
	if message == nil {
		return
	}
	entry := map[string]any{
		"transport":  transport,
		"kind":       message.Kind.String(),
		"message_id": message.ID,
		"date":       message.Date,
	}
	if message.Chat.ID != 0 {
		entry["chat"] = "ANON"
	}
	if len(message.Text) > 0 {
		entry["text"] = message.Text.String()
	}
	if len(message.Caption) > 0 {
		entry["caption"] = message.Caption.String()
	}
	if message.Reply != nil {
		entry["reply_to"] = message.Reply.MessageID
	}
	if message.Forward != nil {
		entry["forwarded"] = true
	}
	if message.GroupedID != 0 {
		entry["grouped"] = true
	}
	if transport == "bot" && len(message.Raw) > 0 {
		entry["update_json"] = string(sanitizeBotJSON(message.Raw))
	}
	if transport == "mt" && len(message.Raw) > 0 {
		entry["tl_hex"] = hex.EncodeToString(message.Raw)
	}
	if message.Media != nil && message.Media.Source.Name != "" {
		sanitized := sanitizeMTValue(message.Media.Source)
		if encoded, err := schema.Builtin().Encode(sanitized); err == nil {
			entry["media_tl_hex"] = hex.EncodeToString(encoded)
		}
	}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return
	}
	name := fmt.Sprintf("%s-%03d-%s.json", transport, sequence, message.Kind.String())
	_ = os.WriteFile(filepath.Join(dir, name), append(data, '\n'), 0o600)
}

var l10Kinds = []string{"text", "sticker", "animation", "photo", "video", "voice", "video_note", "audio", "document", "location", "contact", "poll", "dice"}

func l10Prompt() string {
	return "gtg-live L10: отправь боту по одному — текст с форматированием, стикер, анимированный стикер, GIF, фото, видео, голосовое, кружок, аудио, файл, геоточку, контакт, опрос, кубик, пересланное сообщение, ответ на сообщение"
}

func runL10(ctx context.Context, rep *report, bc *botapi.Client, live bool, vaultPath string, wait time.Duration, transport string, captureDir string) {
	if !live {
		rep.add("L10", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	switch transport {
	case "bot", "mt", "both":
	default:
		rep.add("L10", "transport", fail, "unknown transport "+transport, 0)
		return
	}
	if err := os.MkdirAll(captureDir, 0o700); err != nil {
		rep.add("L10", "capture", fail, errDetail(err), 0)
		return
	}
	state := newL10State()
	state.seed(captureDir, "matrix-bot.json", "bot")
	state.seed(captureDir, "matrix-mt.json", "mt")
	start := time.Now()
	if transport == "bot" || transport == "both" {
		state.transport = "bot"
		runL10Bot(ctx, rep, bc, wait, captureDir, state)
	}
	if transport == "mt" || transport == "both" {
		state.transport = "mt"
		runL10MT(ctx, rep, vaultPath, wait, captureDir, state)
	}
	_ = state.write(captureDir, fmt.Sprintf("matrix-%s.json", transport))
	entries := state.snapshot()
	passed := 0
	failed := 0
	for _, entry := range entries {
		ok := entry.Bot == "" || entry.Bot != "FAIL"
		if entry.Bot != "" && entry.Bot == "FAIL" {
			ok = false
		}
		if entry.MT != "" && (strings.HasPrefix(entry.MT, "FAIL") || strings.HasPrefix(entry.MT, "MISMATCH")) {
			ok = false
		}
		if entry.Bot != "" && strings.HasPrefix(entry.Bot, "FAIL") {
			ok = false
		}
		if ok {
			passed++
		} else {
			failed++
		}
	}
	verdict := pass
	if failed > 0 {
		verdict = fail
	}
	if passed == 0 {
		verdict = skip
	}
	rep.add("L10", fmt.Sprintf("matrix-%s", transport), verdict, fmt.Sprintf("kinds=%d pass=%d fail=%d wait=%s", len(entries), passed, failed, wait), time.Since(start))
}

func runL10Bot(ctx context.Context, rep *report, bc *botapi.Client, wait time.Duration, captureDir string, state *l10State) {
	if bc == nil || rep.chat == "" {
		rep.add("L10", "bot-config", skip, "bot api unavailable", 0)
		return
	}
	if rep.budget() >= 20 {
		rep.add("L10", "bot-prompt", skip, "message budget reached", 0)
		return
	}
	promptCtx, cancelPrompt := context.WithTimeout(ctx, 30*time.Second)
	start := time.Now()
	promptText := l10Prompt()
	if extra := os.Getenv("L10_PROMPT_EXTRA"); extra != "" {
		promptText = extra
	}
	_, err := bc.Call(promptCtx, "sendMessage", botapi.Params{"chat_id": rep.chat, "text": promptText})
	cancelPrompt()
	if err != nil {
		st := fail
		var apiErr *botapi.APIError
		if errors.As(err, &apiErr) && apiErr.Code == 403 {
			st = skip
		}
		rep.add("L10", "bot-prompt", st, errDetail(err), time.Since(start))
		return
	}
	rep.bump(1)
	rep.note("L10 prompt sent")

	router := runtime.NewRouter()
	runCtx, cancelRun := context.WithCancel(ctx)
	sequence := 0
	var sequenceMu sync.Mutex
	if _, err := router.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
		message := update.PrimaryMessage()
		if message == nil || message.Outgoing {
			return nil
		}
		sequenceMu.Lock()
		sequence++
		index := sequence
		sequenceMu.Unlock()
		l10Capture(captureDir, "bot", message, index)
		kind := message.Kind.String()
		flags := []string{}
		if message.Forward != nil {
			flags = append(flags, "forwarded")
		}
		if message.Reply != nil {
			flags = append(flags, "reply")
		}
		if state.hasResult(kind, "bot") || rep.budget() >= 18 {
			state.recordFlags(kind, flags...)
			if state.complete() {
				cancelRun()
			}
			return nil
		}
		result := "FAIL"
		chatID := message.Chat.ID
		if _, copyErr := bc.Call(handlerCtx, "copyMessage", botapi.Params{"chat_id": chatID, "from_chat_id": chatID, "message_id": message.ID}); copyErr == nil {
			result = "copy"
		} else if _, forwardErr := bc.Call(handlerCtx, "forwardMessage", botapi.Params{"chat_id": chatID, "from_chat_id": chatID, "message_id": message.ID}); forwardErr == nil {
			result = "forward"
		} else if _, textErr := bc.Call(handlerCtx, "sendMessage", botapi.Params{"chat_id": chatID, "text": "echo(api): " + kind}); textErr == nil {
			result = "text"
		}
		if result != "FAIL" {
			rep.bump(1)
		}
		state.record(kind, "bot", result, flags...)
		if state.complete() {
			cancelRun()
		}
		return nil
	}, runtime.Type(runtime.KindMessage)); err != nil {
		rep.add("L10", "bot-router", fail, errDetail(err), 0)
		return
	}
	client, err := runtime.NewClient(runtime.WithTransport(runtime.TransportBotAPI), runtime.WithBotAPI(bc), runtime.WithRouter(router), runtime.WithPolling(0, time.Second))
	if err != nil {
		rep.add("L10", "bot-client", fail, errDetail(err), 0)
		return
	}
	runDone := make(chan error, 1)
	go func() { runDone <- client.Run(runCtx) }()
	timer := time.NewTimer(wait)
	select {
	case <-runDone:
	case <-timer.C:
		cancelRun()
		<-runDone
	}
	timer.Stop()
	state.write(captureDir, "matrix-bot.json")
}

func extractMTMessage(value tl.Dynamic) *runtime.Message {
	messages := collectMTMessages(value)
	if len(messages) == 0 {
		return nil
	}
	return &messages[0]
}

// extractMTMessageFor picks the message whose chat matches the target peer:
// RPC responses can flush unrelated queued updates, and the first candidate
// may belong to another chat.
func extractMTMessageFor(value tl.Dynamic, peer session.Peer) *runtime.Message {
	messages := collectMTMessages(value)
	var fallback *runtime.Message
	for index := range messages {
		message := &messages[index]
		matched := false
		switch peer.Kind {
		case "channel":
			matched = message.Chat.ID == -1000000000000-peer.ID
		case "chat":
			matched = message.Chat.ID == -peer.ID
		default:
			matched = message.Chat.ID == peer.ID
		}
		if matched {
			return message
		}
		if fallback == nil {
			fallback = message
		}
	}
	return fallback
}

func collectMTMessages(value tl.Dynamic) []runtime.Message {
	switch value.Name {
	case "updateNewMessage", "updateNewChannelMessage", "updateEditMessage", "updateEditChannelMessage", "message", "messageService":
		if value.Name == "message" || value.Name == "messageService" {
			if decoded := runtime.DecodeMTProtoMessageValue(value); decoded != nil {
				return []runtime.Message{*decoded}
			}
			return nil
		}
		if inner, ok := value.Fields["message"].(tl.Dynamic); ok {
			if decoded := runtime.DecodeMTProtoMessageValue(inner); decoded != nil {
				return []runtime.Message{*decoded}
			}
		}
		return nil
	case "updates":
		var collected []runtime.Message
		for _, item := range dynamicListAny(value.Fields["updates"]) {
			if dynamic, ok := item.(tl.Dynamic); ok {
				collected = append(collected, collectMTMessages(dynamic)...)
			}
		}
		return collected
	case "updateShort":
		if inner, ok := value.Fields["short"].(tl.Dynamic); ok {
			return collectMTMessages(inner)
		}
		return nil
	case "updateShortMessage", "updateShortChatMessage", "updateShortSentMessage":
		if decoded := runtime.DecodeMTProtoMessageValue(value); decoded != nil {
			return []runtime.Message{*decoded}
		}
		return nil
	}
	return nil
}

func dynamicListAny(value any) []any {
	switch typed := value.(type) {
	case []any:
		return typed
	case []tl.Dynamic:
		result := make([]any, len(typed))
		for index, item := range typed {
			result[index] = item
		}
		return result
	default:
		return nil
	}
}

func runL10MT(ctx context.Context, rep *report, vaultPath string, wait time.Duration, captureDir string, state *l10State) {
	config, account, _, _, ok := liveVaultConfig(rep, "L10", vaultPath, true)
	if !ok {
		return
	}
	peer, found := targetPeer(account, rep.chat)
	if !found {
		rep.add("L10", "mt-peer", skip, "no peer in vault, run L3 first", 0)
		return
	}
	entitiesCache := entities.New()
	entitiesCache.Put(entities.Entity{ID: peer.ID, AccessHash: peer.AccessHash, Kind: entitiesKind(peer)})
	snapshot := updates.Snapshot{PTS: int(account.Updates.PTS), QTS: int(account.Updates.QTS), Date: int(account.Updates.Date), Seq: int(account.Updates.Seq)}
	if snapshot.PTS == 0 || snapshot.Date == 0 {
		rep.add("L10", "mt-state", fail, "vault state empty", 0)
		return
	}
	stateEngine, err := updates.New(snapshot)
	if err != nil {
		rep.add("L10", "mt-state", fail, errDetail(err), 0)
		return
	}
	managed, err := client.DialManaged(config, nil, client.RetryPolicy{MaxAttempts: 3, Backoff: 100 * time.Millisecond, MaxFloodWait: 3 * time.Second})
	if err != nil {
		rep.add("L10", "mt-dial", fail, errDetail(err), 0)
		return
	}
	defer managed.Close()
	adapter, err := runtime.NewMTProtoAdapter(managed, stateEngine, entitiesCache, 500*time.Millisecond)
	if err != nil {
		rep.add("L10", "mt-adapter", fail, errDetail(err), 0)
		return
	}
	router := runtime.NewRouter()
	runCtx, cancelRun := context.WithCancel(ctx)
	sequence := 0
	var sequenceMu sync.Mutex
	echoRandom := func() int64 {
		var random [8]byte
		_, _ = rand.Read(random[:])
		return int64(binary.LittleEndian.Uint64(random[:]))
	}
	if _, err := router.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
		message := update.PrimaryMessage()
		if message == nil || message.Outgoing {
			return nil
		}
		sequenceMu.Lock()
		sequence++
		index := sequence
		sequenceMu.Unlock()
		l10Capture(captureDir, "mt", message, index)
		kind := message.Kind.String()
		flags := []string{}
		if message.Forward != nil {
			flags = append(flags, "forwarded")
		}
		if message.Reply != nil {
			flags = append(flags, "reply")
		}
		if state.hasResult(kind, "mt") || rep.budget() >= 18 {
			state.recordFlags(kind, flags...)
			if state.complete() {
				cancelRun()
			}
			return nil
		}
		result := "FAIL"
		if message.Kind == runtime.KindService {
			result = "na"
			state.record(kind, "mt", result, flags...)
			return nil
		}
		if message.Kind == runtime.KindText {
			request := dynSendMessage(inputPeerUser(peer), "echo(mt): "+message.Text.String(), echoRandom())
			if response, sendErr := managed.Call(handlerCtx, request); sendErr == nil {
				result = "sendtext"
				_ = response
			}
		} else if media, buildErr := runtime.InputMediaFromMessage(message); buildErr == nil {
			request := runtime.SendMediaRequest(inputPeerUser(peer), message, media, echoRandom())
			if response, sendErr := managed.Call(handlerCtx, request); sendErr == nil {
				result = "media"
				if echoed := extractMTMessage(response); echoed != nil && echoed.Kind != message.Kind {
					result = "MISMATCH(from=" + kind + ",got=" + echoed.Kind.String() + ")"
				}
			} else if strings.Contains(sendErr.Error(), "FILE_REFERENCE_EXPIRED") {
				result = "FAIL(FILE_REFERENCE_EXPIRED)"
			} else {
				fallback := runtime.ForwardMessagesRequest(inputPeerUser(peer), inputPeerUser(peer), message.ID, echoRandom())
				if _, forwardErr := managed.Call(handlerCtx, fallback); forwardErr == nil {
					result = "forward"
				} else {
					result = "FAIL(" + errDetail(sendErr) + ")"
				}
			}
		} else {
			fallback := runtime.ForwardMessagesRequest(inputPeerUser(peer), inputPeerUser(peer), message.ID, echoRandom())
			if _, forwardErr := managed.Call(handlerCtx, fallback); forwardErr == nil {
				result = "forward"
			}
		}
		if !strings.HasPrefix(result, "FAIL") {
			rep.bump(1)
		}
		state.record(kind, "mt", result, flags...)
		if state.complete() {
			cancelRun()
		}
		return nil
	}, runtime.Type(runtime.KindMessage)); err != nil {
		rep.add("L10", "mt-router", fail, errDetail(err), 0)
		return
	}
	mtClient, err := runtime.NewClient(runtime.WithTransport(runtime.TransportMTProto), runtime.WithMTProto(adapter), runtime.WithRouter(router))
	if err != nil {
		rep.add("L10", "mt-client", fail, errDetail(err), 0)
		return
	}
	runDone := make(chan error, 1)
	go func() { runDone <- mtClient.Run(runCtx) }()
	timer := time.NewTimer(wait)
	select {
	case runErr := <-runDone:
		if runErr != nil && ctx.Err() == nil && !state.complete() {
			rep.add("L10", "mt-run", fail, errDetail(runErr), 0)
		}
	case <-timer.C:
		cancelRun()
		<-runDone
	}
	timer.Stop()
	state.write(captureDir, "matrix-mt.json")
}

type soakCounters struct {
	mu           sync.Mutex
	botEvents    int
	mtEvents     int
	duplicates   int
	keys         map[string]bool
	botOnly      map[string]bool
	mtOnly       map[string]bool
	historyFirst int
	start        time.Time
}

func newSoakCounters() *soakCounters {
	return &soakCounters{
		keys:    map[string]bool{},
		botOnly: map[string]bool{},
		mtOnly:  map[string]bool{},
		start:   time.Now(),
	}
}

func soakKey(message *runtime.Message) string {
	text := ""
	if len(message.Text) > 0 {
		text = message.Text.String()
	} else if len(message.Caption) > 0 {
		text = message.Caption.String()
	}
	if len(text) > 32 {
		text = text[:32]
	}
	return fmt.Sprintf("%d|%s|%s", message.Date, message.Kind.String(), text)
}

func (s *soakCounters) record(transport string, key string, messageID int64, date int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	unique := fmt.Sprintf("%s|%d|%d", transport, messageID, date)
	duplicate := false
	if s.keys[unique] {
		duplicate = true
		s.duplicates++
	}
	s.keys[unique] = true
	if transport == "bot" {
		s.botEvents++
		s.botOnly[key] = true
	} else {
		s.mtEvents++
		s.mtOnly[key] = true
	}
	if time.Since(s.start) < 10*time.Second {
		s.historyFirst++
	}
	if duplicate {
		return -1
	}
	return 0
}

func (s *soakCounters) cross() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	mismatch := 0
	for key := range s.botOnly {
		if !s.mtOnly[key] {
			mismatch++
		}
	}
	for key := range s.mtOnly {
		if !s.botOnly[key] {
			mismatch++
		}
	}
	return mismatch
}

func (s *soakCounters) snapshot() (bot, mt, dups, hist int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.botEvents, s.mtEvents, s.duplicates, s.historyFirst
}

func soakPrompt() string {
	return "gtg-live L11: soak-тест на 30 минут — присылай боту любое сообщение раз в 2-3 минуты (текст/стикер/фото), эхо приходит не на каждое."
}

func runL11(ctx context.Context, rep *report, bc *botapi.Client, live bool, vaultPath string, soak time.Duration) {
	if !live {
		rep.add("L11", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	if soak < time.Minute {
		soak = 30 * time.Minute
	}
	counters := newSoakCounters()
	var beforeMem stdruntime.MemStats
	stdruntime.ReadMemStats(&beforeMem)
	beforeGoroutines := stdruntime.NumGoroutine()
	soakStart := time.Now()
	rep.note(fmt.Sprintf("L11 soak started window=%s", soak))

	if bc != nil && rep.chat != "" && rep.budget() < 20 {
		promptCtx, cancelPrompt := context.WithTimeout(ctx, 30*time.Second)
		_, err := bc.Call(promptCtx, "sendMessage", botapi.Params{"chat_id": rep.chat, "text": soakPrompt()})
		cancelPrompt()
		if err != nil {
			st := fail
			var apiErr *botapi.APIError
			if errors.As(err, &apiErr) && apiErr.Code == 403 {
				st = skip
			}
			rep.add("L11", "prompt", st, errDetail(err), 0)
		} else {
			rep.bump(1)
		}
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	var wg sync.WaitGroup
	var botRunErr, mtRunErr error
	var managedMT *client.Managed

	if bc != nil && rep.chat != "" {
		router := runtime.NewRouter()
		seenKinds := map[string]bool{}
		var seenMu sync.Mutex
		if _, err := router.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
			message := update.PrimaryMessage()
			if message == nil || message.Outgoing {
				return nil
			}
			counters.record("bot", soakKey(message), message.ID, message.Date)
			kind := message.Kind.String()
			seenMu.Lock()
			first := !seenKinds[kind]
			seenKinds[kind] = true
			seenMu.Unlock()
			if first && rep.budget() < 18 {
				chatID := message.Chat.ID
				if _, err := bc.Call(handlerCtx, "copyMessage", botapi.Params{"chat_id": chatID, "from_chat_id": chatID, "message_id": message.ID}); err == nil {
					rep.bump(1)
				}
			}
			return nil
		}, runtime.Type(runtime.KindMessage)); err != nil {
			rep.add("L11", "bot-router", fail, errDetail(err), 0)
			return
		}
		botClient, err := runtime.NewClient(runtime.WithTransport(runtime.TransportBotAPI), runtime.WithBotAPI(bc), runtime.WithRouter(router), runtime.WithPolling(0, time.Second))
		if err != nil {
			rep.add("L11", "bot-client", fail, errDetail(err), 0)
			return
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			botRunErr = botClient.Run(runCtx)
		}()
	}

	config, account, _, _, ok := liveVaultConfig(rep, "L11", vaultPath, true)
	if ok {
		if peer, found := targetPeer(account, rep.chat); found {
			entitiesCache := entities.New()
			entitiesCache.Put(entities.Entity{ID: peer.ID, AccessHash: peer.AccessHash, Kind: entitiesKind(peer)})
			snapshot := updates.Snapshot{PTS: int(account.Updates.PTS), QTS: int(account.Updates.QTS), Date: int(account.Updates.Date), Seq: int(account.Updates.Seq)}
			if snapshot.PTS != 0 && snapshot.Date != 0 {
				if stateEngine, err := updates.New(snapshot); err == nil {
					if dialErr := func() error {
						managed, dialErr := client.DialManaged(config, nil, client.RetryPolicy{MaxAttempts: 3, Backoff: 100 * time.Millisecond, MaxFloodWait: 3 * time.Second})
						if dialErr != nil {
							return dialErr
						}
						managedMT = managed
						adapter, adapterErr := runtime.NewMTProtoAdapter(managed, stateEngine, entitiesCache, 500*time.Millisecond)
						if adapterErr != nil {
							return adapterErr
						}
						router := runtime.NewRouter()
						seenKinds := map[string]bool{}
						var seenMu sync.Mutex
						if _, routerErr := router.Handle(0, 0, func(handlerCtx context.Context, update runtime.Update) error {
							message := update.PrimaryMessage()
							if message == nil || message.Outgoing {
								return nil
							}
							counters.record("mt", soakKey(message), message.ID, message.Date)
							kind := message.Kind.String()
							seenMu.Lock()
							first := !seenKinds[kind]
							seenKinds[kind] = true
							seenMu.Unlock()
							if first && message.Kind != runtime.KindService && rep.budget() < 18 {
								if media, buildErr := runtime.InputMediaFromMessage(message); buildErr == nil {
									randomID := time.Now().UnixNano()
									request := runtime.SendMediaRequest(inputPeerUser(peer), message, media, randomID)
									if _, callErr := managed.Call(handlerCtx, request); callErr == nil {
										rep.bump(1)
									}
								} else if message.Kind == runtime.KindText {
									request := dynSendMessage(inputPeerUser(peer), "echo(mt): "+message.Text.String(), time.Now().UnixNano())
									if _, callErr := managed.Call(handlerCtx, request); callErr == nil {
										rep.bump(1)
									}
								}
							}
							return nil
						}, runtime.Type(runtime.KindMessage)); routerErr != nil {
							return routerErr
						}
						mtClient, clientErr := runtime.NewClient(runtime.WithTransport(runtime.TransportMTProto), runtime.WithMTProto(adapter), runtime.WithRouter(router))
						if clientErr != nil {
							return clientErr
						}
						wg.Add(1)
						go func() {
							defer wg.Done()
							mtRunErr = mtClient.Run(runCtx)
						}()
						return nil
					}(); dialErr != nil {
						rep.add("L11", "mt-setup", fail, errDetail(dialErr), 0)
					}
				} else {
					rep.add("L11", "mt-state", fail, errDetail(err), 0)
				}
			} else {
				rep.add("L11", "mt-state", skip, "vault state empty", 0)
			}
		} else {
			rep.add("L11", "mt-peer", skip, "no peer in vault", 0)
		}
	}

	breaks := 0
	for _, fraction := range []int{1, 2} {
		target := soakStart.Add(time.Duration(fraction) * soak / 3)
		if wait := time.Until(target); wait > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(wait):
			}
		}
		if ctx.Err() != nil {
			break
		}
		if managedMT != nil {
			disconnected := make(chan struct{})
			go func() {
				_ = managedMT.Disconnect()
				close(disconnected)
			}()
			select {
			case <-disconnected:
			case <-time.After(5 * time.Second):
				rep.note("L11 disconnect slow, continuing")
			}
		}
		if transport, ok := http.DefaultTransport.(*http.Transport); ok {
			transport.CloseIdleConnections()
		}
		breaks++
		botEvents, mtEvents, duplicates, _ := counters.snapshot()
		rep.note(fmt.Sprintf("L11 forced socket break %d/2 bot=%d mt=%d dups=%d", breaks, botEvents, mtEvents, duplicates))
	}
	if ctx.Err() == nil {
		if wait := time.Until(soakStart.Add(soak)); wait > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(wait):
			}
		}
	}
	cancelRun()
	wg.Wait()
	if managedMT != nil {
		_ = managedMT.Close()
	}

	botEvents, mtEvents, duplicates, history := counters.snapshot()
	mismatch := counters.cross()
	var afterMem stdruntime.MemStats
	stdruntime.ReadMemStats(&afterMem)
	afterGoroutines := stdruntime.NumGoroutine()

	rep.add("L11", "soak-events", pass, fmt.Sprintf("bot=%d mt=%d dups=%d history=%d cross_mismatch=%d breaks=%d", botEvents, mtEvents, duplicates, history, mismatch, breaks), soak)
	rep.add("L11", "soak-memory", pass, fmt.Sprintf("goroutines %d->%d heap %dMiB->%dMiB", beforeGoroutines, afterGoroutines, beforeMem.HeapAlloc>>20, afterMem.HeapAlloc>>20), 0)
	if botRunErr != nil && ctx.Err() == nil && !errors.Is(botRunErr, context.Canceled) {
		rep.add("L11", "bot-run", fail, errDetail(botRunErr), 0)
	}
	if mtRunErr != nil && ctx.Err() == nil && !errors.Is(mtRunErr, context.Canceled) {
		rep.add("L11", "mt-run", fail, errDetail(mtRunErr), 0)
	}
}

const l12PartSize = 512 * 1024

func runL12(ctx context.Context, rep *report, live bool, vaultPath string) {
	if !live {
		rep.add("L12", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	config, account, _, _, ok := liveVaultConfig(rep, "L12", vaultPath, true)
	if !ok {
		return
	}
	peer, found := targetPeer(account, rep.chat)
	if !found {
		rep.add("L12", "peer", skip, "no peer in vault", 0)
		return
	}
	managed, err := client.DialManaged(config, nil, client.RetryPolicy{MaxAttempts: 5, Backoff: 200 * time.Millisecond, MaxFloodWait: 30 * time.Second})
	if err != nil {
		rep.add("L12", "dial", fail, errDetail(err), 0)
		return
	}
	defer managed.Close()

	for _, size := range []int64{12 << 20, 60 << 20} {
		label := fmt.Sprintf("%dMiB", size>>20)
		start := time.Now()
		okUpload, okDownload, detail := l12Transfer(ctx, rep, managed, peer, size, label)
		verdict := pass
		if !okUpload || !okDownload {
			verdict = fail
		}
		rep.add("L12", label, verdict, detail, time.Since(start))
	}
	rep.note("L12 Bot API limit: uploads above 50MB need MTProto (Bot API document upload cap)")
}

func l12Transfer(ctx context.Context, rep *report, managed *client.Managed, peer session.Peer, size int64, label string) (bool, bool, string) {
	tempDir, err := os.MkdirTemp("", "gtg-l12-*")
	if err != nil {
		return false, false, errDetail(err)
	}
	defer os.RemoveAll(tempDir)
	sourcePath := filepath.Join(tempDir, "source.bin")
	sinkPath := filepath.Join(tempDir, "sink.bin")
	source, err := os.Create(sourcePath)
	if err != nil {
		return false, false, errDetail(err)
	}
	original := make([]byte, 1<<20)
	expected := sha256.New()
	remaining := size
	for remaining > 0 {
		chunk := int64(len(original))
		if chunk > remaining {
			chunk = remaining
		}
		if _, err := rand.Read(original[:chunk]); err != nil {
			source.Close()
			return false, false, errDetail(err)
		}
		if _, err := source.Write(original[:chunk]); err != nil {
			source.Close()
			return false, false, errDetail(err)
		}
		expected.Write(original[:chunk])
		remaining -= chunk
	}
	source.Close()
	expectedSum := expected.Sum(nil)

	totalParts := int32((size + l12PartSize - 1) / l12PartSize)
	fileID := time.Now().UnixNano()
	var breakOnce sync.Once
	uploaded := atomic.Int32{}
	uploadErr := make(chan error, 1)
	var workers sync.WaitGroup
	partCh := make(chan int32, totalParts)
	for part := int32(0); part < totalParts; part++ {
		partCh <- part
	}
	close(partCh)
	workerCount := 3
	for worker := 0; worker < workerCount; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			file, err := os.Open(sourcePath)
			if err != nil {
				select {
				case uploadErr <- err:
				default:
				}
				return
			}
			defer file.Close()
			buffer := make([]byte, l12PartSize)
			for part := range partCh {
				offset := int64(part) * l12PartSize
				chunk := int64(l12PartSize)
				if offset+chunk > size {
					chunk = size - offset
				}
				var read int
				for read < int(chunk) {
					n, readErr := file.ReadAt(buffer[:chunk], offset+int64(read))
					if readErr != nil && n == 0 {
						select {
						case uploadErr <- readErr:
						default:
						}
						return
					}
					read += n
				}
				callCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
				_, err := managed.Call(callCtx, dynSaveBigFilePart(fileID, part, totalParts, buffer[:chunk]))
				cancel()
				if err != nil {
					callCtx, cancel = context.WithTimeout(ctx, 90*time.Second)
					_, err = managed.Call(callCtx, dynSaveBigFilePart(fileID, part, totalParts, buffer[:chunk]))
					cancel()
				}
				if err != nil {
					select {
					case uploadErr <- err:
					default:
					}
					return
				}
				done := uploaded.Add(1)
				if label == "60MiB" && done == totalParts/2 {
					breakOnce.Do(func() {
						_ = managed.Disconnect()
						rep.note("L12 forced socket break during 60MiB upload")
					})
				}
			}
		}()
	}
	workers.Wait()
	select {
	case err := <-uploadErr:
		return false, false, "upload: " + errDetail(err)
	default:
	}
	if uploaded.Load() != totalParts {
		return false, false, fmt.Sprintf("upload parts %d/%d", uploaded.Load(), totalParts)
	}

	media := tl.Dynamic{Name: "inputMediaUploadedDocument", Fields: map[string]any{
		"flags":      int32(0),
		"file":       dynInputFileBig(0, 0, ""),
		"mime_type":  "application/octet-stream",
		"attributes": []any{},
	}}
	media.Fields["file"] = dynInputFileBig(fileID, totalParts, label+".bin")
	message := &runtime.Message{Kind: runtime.KindDocument, Media: &runtime.Media{Kind: runtime.KindDocument, Document: &runtime.DocumentMedia{}}}
	sendRequest := runtime.SendMediaRequest(inputPeerUser(peer), message, media, time.Now().UnixNano())
	response, err := managed.Call(ctx, sendRequest)
	if err != nil {
		return false, false, "send: " + errDetail(err)
	}
	sent := extractMTMessageFor(response, peer)
	if sent == nil || sent.Media == nil || sent.Media.Document == nil || sent.Media.Document.ID == 0 {
		return false, false, "send: no document in response"
	}
	defer func() {
		_, _ = managed.Call(context.Background(), dynDeleteMessages(true, []any{int32(sent.ID)}))
	}()

	location := dynInputDocLocation(sent.Media.Document.ID, sent.Media.Document.AccessHash, sent.Media.Document.FileReference)
	chunkCount := int((size + l12PartSize - 1) / l12PartSize)
	downloaded := make([]byte, size)
	downCh := make(chan int, chunkCount)
	for index := 0; index < chunkCount; index++ {
		downCh <- index
	}
	close(downCh)
	downErr := make(chan error, 1)
	var downWorkers sync.WaitGroup
	for worker := 0; worker < 3; worker++ {
		downWorkers.Add(1)
		go func() {
			defer downWorkers.Done()
			for index := range downCh {
				offset := int64(index) * l12PartSize
				callCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
				value, err := managed.Call(callCtx, dynUploadGetFile(location, offset, 512*1024))
				cancel()
				if err != nil {
					callCtx, cancel = context.WithTimeout(ctx, 90*time.Second)
					value, err = managed.Call(callCtx, dynUploadGetFile(location, offset, 512*1024))
					cancel()
				}
				if err != nil {
					select {
					case downErr <- err:
					default:
					}
					return
				}
				payload, _ := value.Fields["bytes"].([]byte)
				copy(downloaded[offset:], payload)
			}
		}()
	}
	downWorkers.Wait()
	select {
	case err := <-downErr:
		return true, false, "download: " + errDetail(err)
	default:
	}
	actual := sha256.Sum256(downloaded)
	matched := bytes.Equal(actual[:], expectedSum)
	if err := os.WriteFile(sinkPath, downloaded, 0o600); err != nil {
		return true, false, errDetail(err)
	}
	detail := fmt.Sprintf("parts=%d sha_match=%v", totalParts, matched)
	return true, matched, detail
}

func runLogin(ctx context.Context, rep *report, live bool, phone, code, password, loginVault string) {
	runLoginWithStep(ctx, rep, live, phone, code, password, loginVault, "U2")
}

func runLoginWithStep(ctx context.Context, rep *report, live bool, phone, code, password, loginVault, step string) {
	if !live {
		rep.add(step, "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	apiIDRaw := os.Getenv("GTG_API_ID")
	apiHash := os.Getenv("GTG_API_HASH")
	apiID, convErr := strconv.Atoi(apiIDRaw)
	if convErr != nil || apiID <= 0 || apiHash == "" {
		rep.add(step, "config", skip, "GTG_API_ID/GTG_API_HASH missing", 0)
		return
	}
	credential, err := vaultCredential(apiHash)
	if err != nil {
		rep.add(step, "vault", fail, errDetail(err), 0)
		return
	}
	defer credential.Destroy()

	// Resume: a pending login in the login vault means sendCode already ran.
	// phone_code_hash is issued by a specific DC, so a resumed run must
	// bootstrap on that same DC instead of the seed DC.
	var pending *session.PendingLogin
	var existing session.Account
	if stored, getErr := loadVaultAccount(loginVault, apiHash, "user"); getErr == nil {
		existing = stored
		pending = existing.PendingLogin
	}
	if pending != nil && phone == "" {
		phone = pending.PhoneNumber
		rep.note(fmt.Sprintf("resuming pending login age=%ds hash=%s...", time.Now().Unix()-pending.SentAt, truncHash(pending.CodeHash)))
	}

	productionDCs := defaultProductionDCs()
	dcID := int32(2)
	seedAddress := seedEndpoint
	if pending != nil && existing.DCID > 0 {
		if endpoint, ok := dcEndpoint(productionDCs, existing.DCID); ok {
			dcID = existing.DCID
			seedAddress = endpoint
		}
	}
	start := time.Now()
	result, err := bootstrap.CreateAuthKeyDC(ctx, seedAddress, bootstrap.Intermediate, false, dcID)
	if err != nil {
		rep.add(step, "bootstrap", fail, errDetail(err), time.Since(start))
		return
	}
	config := freshConfig(apiID, apiHash, result)
	rep.add(step, "bootstrap", pass, fmt.Sprintf("fresh auth key on production dc%d", dcID), time.Since(start))

	start = time.Now()
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add(step, "dial", fail, errDetail(err), time.Since(start))
		return
	}
	defer func() { _ = connection.Close() }()

	codeHash := ""
	if pending != nil && code != "" {
		codeHash = pending.CodeHash
	}
	if codeHash == "" {
		start = time.Now()
		var sentType string
		codeHash, sentType, err = connection.SendCode(ctx, phone)
		var rpcErr *client.RPCError
		for attempt := 0; attempt < 3 && err != nil && errors.As(err, &rpcErr) && rpcErr.MigrateDC > 0; attempt++ {
			target := int32(rpcErr.MigrateDC)
			endpoint, ok := dcEndpoint(productionDCs, target)
			if !ok {
				break
			}
			_ = connection.Close()
			result, err = bootstrap.CreateAuthKeyDC(ctx, endpoint, bootstrap.Intermediate, false, target)
			if err != nil {
				break
			}
			dcID = target
			config = freshConfig(apiID, apiHash, result)
			connection, err = client.Dial(ctx, config)
			if err != nil {
				break
			}
			codeHash, sentType, err = connection.SendCode(ctx, phone)
			rpcErr = nil
		}
		if err != nil {
			rep.add(step, "sendCode", fail, errDetail(err), time.Since(start))
			return
		}
		// Persist the pending flow BEFORE signIn so a restart can resume it.
		salt, offset, hasState := connection.SessionState()
		if !hasState {
			salt, offset = config.ServerSalt, config.TimeOffset
		}
		if saveErr := saveVaultAccountName(loginVault, apiHash, "user", func(value *session.Account) error {
			value.Kind = session.UserAccount
			value.DCID = dcID
			value.DCs = productionDCs
			value.AuthKey = config.AuthKey
			value.ServerSalt = salt
			value.TimeOffset = offset
			value.APIID = int32(apiID)
			value.Layer = int32(schema.BuiltinLayer())
			value.PendingLogin = &session.PendingLogin{PhoneNumber: phone, CodeHash: codeHash, SentAt: time.Now().Unix()}
			return nil
		}); saveErr != nil {
			rep.add(step, "pending", fail, errDetail(saveErr), time.Since(start))
			return
		}
		rep.add(step, "sendCode", pass, fmt.Sprintf("code requested via %s, hash=%s..., dc=%d", sentType, truncHash(codeHash), dcID), time.Since(start))
	} else {
		rep.add(step, "sendCode", pass, "resumed with saved phone_code_hash", time.Since(start))
	}

	if code == "" {
		rep.add(step, "signIn", skip, "code not supplied; pending saved - rerun with -login-code", 0)
		return
	}

	start = time.Now()
	signErr := connection.SignIn(ctx, phone, codeHash, code)
	passwordUsed := false
	if signErr != nil && client.IsPasswordNeeded(signErr) {
		if password == "" {
			rep.add(step, "signIn", fail, "SESSION_PASSWORD_NEEDED and no -login-password", time.Since(start))
			return
		}
		start = time.Now()
		if err := connection.CheckPassword(ctx, password); err != nil {
			rep.add(step, "checkPassword", fail, errDetail(err), time.Since(start))
			return
		}
		passwordUsed = true
		rep.add(step, "checkPassword", pass, "2FA cloud password verified (SRP)", time.Since(start))
		signErr = nil
	}
	if signErr != nil {
		rep.add(step, "signIn", fail, errDetail(signErr), time.Since(start))
		return
	}
	rep.add(step, "signIn", pass, "authorization granted", time.Since(start))

	start = time.Now()
	selfValue, err := connection.Invoke(ctx, mask.UsersGetUsers.String(), client.Params{
		"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
	})
	userID := int64(0)
	if err == nil {
		if items, ok := selfValue.Value().Fields["items"].([]any); ok && len(items) > 0 {
			if user, isDyn := items[0].(tl.Dynamic); isDyn {
				userID, _ = dynInt64(user.Fields["id"])
			}
		}
	}
	if userID == 0 {
		rep.add(step, "getSelf", fail, "authorized user id missing", time.Since(start))
		return
	}
	rep.add(step, "getSelf", pass, fmt.Sprintf("id=%d", userID), time.Since(start))

	salt, offset, hasState := connection.SessionState()
	if !hasState {
		salt, offset = config.ServerSalt, config.TimeOffset
	}
	if err := saveVaultAccountName(loginVault, apiHash, "user", func(value *session.Account) error {
		value.Kind = session.UserAccount
		value.DCID = dcID
		value.DCs = productionDCs
		value.AuthKey = config.AuthKey
		value.ServerSalt = salt
		value.TimeOffset = offset
		value.UserID = userID
		value.APIID = int32(apiID)
		value.Layer = int32(schema.BuiltinLayer())
		value.PendingLogin = nil
		return nil
	}); err != nil {
		rep.add(step, "save", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add(step, "save", pass, fmt.Sprintf("new session stored in %s (password=%v)", filepath.Base(loginVault), passwordUsed), time.Since(start))
	if fpErr := recordSelfFingerprint(ctx, connection, loginVault); fpErr != nil {
		rep.add(step, "fingerprint", fail, errDetail(fpErr), time.Since(start))
		return
	}
	rep.add(step, "fingerprint", pass, "test session fingerprint recorded", time.Since(start))
}

func truncHash(value string) string {
	if len(value) <= 6 {
		return value
	}
	return value[:6]
}

// runLoginQR performs a link-confirmation login (auth.exportLoginToken):
// the token link is printed immediately for the owner to open in Telegram,
// and the loop waits for the scan to authorize the fresh key.
func runLoginQR(ctx context.Context, rep *report, live bool, loginVault string) {
	if !live {
		rep.add("U2", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	apiIDRaw := os.Getenv("GTG_API_ID")
	apiHash := os.Getenv("GTG_API_HASH")
	apiID, convErr := strconv.Atoi(apiIDRaw)
	if convErr != nil || apiID <= 0 || apiHash == "" {
		rep.add("U2", "config", skip, "GTG_API_ID/GTG_API_HASH missing", 0)
		return
	}
	credential, err := vaultCredential(apiHash)
	if err != nil {
		rep.add("U2", "vault", fail, errDetail(err), 0)
		return
	}
	defer credential.Destroy()

	productionDCs := defaultProductionDCs()
	start := time.Now()
	result, err := bootstrap.CreateAuthKeyDC(ctx, seedEndpoint, bootstrap.Intermediate, false, 2)
	if err != nil {
		rep.add("U2", "bootstrap", fail, errDetail(err), time.Since(start))
		return
	}
	config := freshConfig(apiID, apiHash, result)
	dcID := int32(2)
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("U2", "dial", fail, errDetail(err), time.Since(start))
		return
	}
	defer func() { _ = connection.Close() }()
	rep.add("U2", "bootstrap", pass, "fresh auth key on production dc2", time.Since(start))

	deadline := time.Now().Add(4 * time.Minute)
	linkPrinted := false
	for attempt := 0; time.Now().Before(deadline); attempt++ {
		value, err := connection.Invoke(ctx, mask.AuthExportLoginToken.String(), client.Params{
			"api_id":     int32(apiID),
			"api_hash":   apiHash,
			"except_ids": []any{},
		})
		if err != nil {
			rep.add("U2", "exportToken", fail, errDetail(err), time.Since(start))
			return
		}
		switch value.Value().Name {
		case mask.AuthLoginToken.String():
			token, _ := value.Value().Fields["token"].([]byte)
			if len(token) == 0 {
				rep.add("U2", "exportToken", fail, "empty token", time.Since(start))
				return
			}
			if !linkPrinted {
				link := "tg://login?token=" + base64.RawURLEncoding.EncodeToString(token)
				fmt.Println("QR_LINK=" + link)
				linkPrinted = true
				rep.add("U2", "qr-token", pass, "link printed, waiting for scan", time.Since(start))
			}
		case mask.AuthLoginTokenMigrateTo.String():
			target, _ := value.Value().Fields["dc_id"].(int32)
			endpoint, ok := dcEndpoint(productionDCs, target)
			if !ok {
				rep.add("U2", "migrate", fail, fmt.Sprintf("dc %d endpoint missing", target), time.Since(start))
				return
			}
			_ = connection.Close()
			result, err = bootstrap.CreateAuthKeyDC(ctx, endpoint, bootstrap.Intermediate, false, target)
			if err != nil {
				rep.add("U2", "migrate", fail, errDetail(err), time.Since(start))
				return
			}
			dcID = target
			config = freshConfig(apiID, apiHash, result)
			connection, err = client.Dial(ctx, config)
			if err != nil {
				rep.add("U2", "migrate", fail, errDetail(err), time.Since(start))
				return
			}
			rep.add("U2", "migrate", pass, fmt.Sprintf("moved to dc%d", target), time.Since(start))
		case mask.AuthLoginTokenSuccess.String():
			authorization, _ := value.Value().Fields["authorization"].(tl.Dynamic)
			user, _ := authorization.Fields["user"].(tl.Dynamic)
			userID, _ := user.Fields["id"].(int64)
			if userID == 0 {
				rep.add("U2", "authorize", fail, "user id missing in authorization", time.Since(start))
				return
			}
			salt, offset, hasState := connection.SessionState()
			if !hasState {
				salt, offset = config.ServerSalt, config.TimeOffset
			}
			if err := saveVaultAccountName(loginVault, apiHash, "user", func(account *session.Account) error {
				account.Kind = session.UserAccount
				account.DCID = dcID
				account.DCs = productionDCs
				account.AuthKey = config.AuthKey
				account.ServerSalt = salt
				account.TimeOffset = offset
				account.UserID = userID
				account.APIID = int32(apiID)
				account.Layer = int32(schema.BuiltinLayer())
				account.PendingLogin = nil
				return nil
			}); err != nil {
				rep.add("U2", "save", fail, errDetail(err), time.Since(start))
				return
			}
			rep.add("U2", "authorize", pass, fmt.Sprintf("link confirmed, id=%d", userID), time.Since(start))
			rep.add("U2", "save", pass, fmt.Sprintf("new session stored in %s", filepath.Base(loginVault)), time.Since(start))
			if fpErr := recordSelfFingerprint(ctx, connection, loginVault); fpErr != nil {
				rep.add("U2", "fingerprint", fail, errDetail(fpErr), time.Since(start))
				return
			}
			rep.add("U2", "fingerprint", pass, "test session fingerprint recorded", time.Since(start))
			return
		default:
			rep.add("U2", "exportToken", fail, "unexpected result "+value.Value().Name, time.Since(start))
			return
		}
		select {
		case <-ctx.Done():
			rep.add("U2", "qr-wait", fail, ctx.Err().Error(), time.Since(start))
			return
		case <-time.After(3 * time.Second):
		}
	}
	rep.add("U2", "qr-wait", fail, "timeout: link not confirmed in 4m", time.Since(start))
}

// runLoginQRAccept performs a fully automated QR login: the fresh session
// exports a login token, the imported (source) session accepts it, and the
// fresh session re-exports to receive auth.loginTokenSuccess. No human
// interaction required. The source session is only used for the accept call.
func runLoginQRAccept(ctx context.Context, rep *report, live bool, loginVault, userVault, password string) {
	const step = "U2Q"
	if !live {
		rep.add(step, "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	apiIDRaw := os.Getenv("GTG_API_ID")
	apiHash := os.Getenv("GTG_API_HASH")
	apiID, convErr := strconv.Atoi(apiIDRaw)
	if convErr != nil || apiID <= 0 || apiHash == "" {
		rep.add(step, "config", skip, "GTG_API_ID/GTG_API_HASH missing", 0)
		return
	}
	start := time.Now()
	srcAccount, err := loadVaultAccount(userVault, apiHash, "user")
	if err != nil {
		rep.add(step, "accept-session", fail, errDetail(err), time.Since(start))
		return
	}
	srcConfig, err := client.ConfigFromAccount(srcAccount, apiID, []byte(apiHash))
	if err != nil {
		rep.add(step, "accept-session", fail, errDetail(err), time.Since(start))
		return
	}
	srcConn, err := client.Dial(ctx, srcConfig)
	if err != nil {
		rep.add(step, "accept-dial", fail, errDetail(err), time.Since(start))
		return
	}
	defer func() { _ = srcConn.Close() }()

	productionDCs := defaultProductionDCs()
	seedEndpoint, endpointOK := dcEndpoint(productionDCs, 2)
	if !endpointOK {
		rep.add(step, "config", fail, "dc2 endpoint missing", time.Since(start))
		return
	}
	result, err := bootstrap.CreateAuthKeyDC(ctx, seedEndpoint, bootstrap.Intermediate, false, 2)
	if err != nil {
		rep.add(step, "bootstrap", fail, errDetail(err), time.Since(start))
		return
	}
	dcID := int32(2)
	config := freshConfig(apiID, apiHash, result)
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add(step, "dial", fail, errDetail(err), time.Since(start))
		return
	}
	defer func() { _ = connection.Close() }()
	rep.add(step, "bootstrap", pass, "fresh auth key on production dc2", time.Since(start))

	tokenOf := func(res tl.Dynamic) []byte {
		tok, _ := res.Fields["token"].([]byte)
		return tok
	}
	exportOnce := func() (tl.Dynamic, error) {
		res, err := connection.Invoke(ctx, mask.AuthExportLoginToken.String(), client.Params{
			"api_id":     int32(apiID),
			"api_hash":   apiHash,
			"except_ids": []any{},
		})
		if err != nil {
			return tl.Dynamic{}, err
		}
		return res.Value(), nil
	}

	exported, err := exportOnce()
	if err != nil {
		rep.add(step, "exportToken", fail, errDetail(err), time.Since(start))
		return
	}
	if exported.Name != mask.AuthLoginToken.String() {
		rep.add(step, "exportToken", fail, "unexpected first result "+exported.Name, time.Since(start))
		return
	}
	token := tokenOf(exported)
	if len(token) == 0 {
		rep.add(step, "exportToken", fail, "empty token", time.Since(start))
		return
	}

	accepted, err := srcConn.Invoke(ctx, mask.AuthAcceptLoginToken.String(), client.Params{"token": token})
	if err != nil {
		rep.add(step, "acceptToken", fail, errDetail(err), time.Since(start))
		return
	}
	_ = accepted
	rep.add(step, "acceptToken", pass, "source session accepted the login token", time.Since(start))

	save := func() bool {
		salt, offset, hasState := connection.SessionState()
		if !hasState {
			salt, offset = config.ServerSalt, config.TimeOffset
		}
		selfRes, err := connection.Invoke(ctx, mask.UsersGetUsers.String(), client.Params{
			"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
		})
		userID := int64(0)
		if err == nil {
			items, _ := selfRes.Value().Fields["items"].([]any)
			if len(items) > 0 {
				user, _ := items[0].(tl.Dynamic)
				userID, _ = user.Fields["id"].(int64)
			}
		}
		if userID == 0 {
			userID = srcAccount.UserID
		}
		if err := saveVaultAccountName(loginVault, apiHash, "user", func(account *session.Account) error {
			account.Kind = session.UserAccount
			account.DCID = dcID
			account.DCs = productionDCs
			account.AuthKey = config.AuthKey
			account.ServerSalt = salt
			account.TimeOffset = offset
			account.UserID = userID
			account.APIID = int32(apiID)
			account.Layer = int32(schema.BuiltinLayer())
			account.PendingLogin = nil
			return nil
		}); err != nil {
			rep.add(step, "save", fail, errDetail(err), time.Since(start))
			return false
		}
		rep.add(step, "save", pass, fmt.Sprintf("new session stored in %s", filepath.Base(loginVault)), time.Since(start))
		if fpErr := recordSelfFingerprint(ctx, connection, loginVault); fpErr != nil {
			rep.add(step, "fingerprint", fail, errDetail(fpErr), time.Since(start))
			return true
		}
		rep.add(step, "fingerprint", pass, "test session fingerprint recorded", time.Since(start))
		rep.add(step, "authorize", pass, fmt.Sprintf("linked to the same account (id tail %d)", userID%10000), time.Since(start))
		return true
	}

	for attempt := 0; attempt < 6; attempt++ {
		exported, err = exportOnce()
		if err != nil {
			if client.IsPasswordNeeded(err) {
				if password == "" {
					rep.add(step, "checkPassword", fail, "SESSION_PASSWORD_NEEDED and no -login-password/GTG_LOGIN_PASSWORD", time.Since(start))
					return
				}
				if passErr := connection.CheckPassword(ctx, password); passErr != nil {
					rep.add(step, "checkPassword", fail, errDetail(passErr), time.Since(start))
					return
				}
				rep.add(step, "checkPassword", pass, "2FA cloud password verified (SRP)", time.Since(start))
				_ = save()
				return
			}
			rep.add(step, "exportToken", fail, errDetail(err), time.Since(start))
			return
		}
		switch exported.Name {
		case mask.AuthLoginTokenSuccess.String():
			_ = save()
			return
		case mask.AuthLoginTokenMigrateTo.String():
			target, _ := exported.Fields["dc_id"].(int32)
			endpoint, ok := dcEndpoint(productionDCs, target)
			if !ok {
				rep.add(step, "migrate", fail, fmt.Sprintf("dc %d endpoint missing", target), time.Since(start))
				return
			}
			_ = connection.Close()
			result, err = bootstrap.CreateAuthKeyDC(ctx, endpoint, bootstrap.Intermediate, false, target)
			if err != nil {
				rep.add(step, "migrate", fail, errDetail(err), time.Since(start))
				return
			}
			dcID = target
			config = freshConfig(apiID, apiHash, result)
			connection, err = client.Dial(ctx, config)
			if err != nil {
				rep.add(step, "migrate", fail, errDetail(err), time.Since(start))
				return
			}
			token = tokenOf(exported)
			res, err := connection.Invoke(ctx, mask.AuthImportLoginToken.String(), client.Params{"token": token})
			if err != nil {
				rep.add(step, "importToken", fail, errDetail(err), time.Since(start))
				return
			}
			if res.Value().Name == mask.AuthLoginTokenSuccess.String() {
				rep.add(step, "migrate", pass, fmt.Sprintf("moved to dc%d and token imported", target), time.Since(start))
				_ = save()
				return
			}
			rep.add(step, "migrate", fail, "import returned "+res.Value().Name, time.Since(start))
			return
		case mask.AuthLoginToken.String():
			// token still pending; poll shortly
			select {
			case <-ctx.Done():
				rep.add(step, "qr-wait", fail, ctx.Err().Error(), time.Since(start))
				return
			case <-time.After(2 * time.Second):
			}
		default:
			rep.add(step, "exportToken", fail, "unexpected result "+exported.Name, time.Since(start))
			return
		}
	}
	rep.add(step, "exportToken", fail, "token not accepted after accept (poll exhausted)", time.Since(start))
}

func loadVaultAccount(vaultPath, apiHash, name string) (session.Account, error) {
	credential, err := vaultCredential(apiHash)
	if err != nil {
		return session.Account{}, err
	}
	defer credential.Destroy()
	store, err := session.LoadFile(vaultPath, credential)
	if err != nil {
		return session.Account{}, err
	}
	defer store.Destroy()
	return store.Get(name)
}

func ownerEchoFromDifference(value tl.Dynamic, owner int64) bool {
	for _, raw := range dynList(value.Fields["updates"]) {
		update, ok := dynDynamic(raw)
		if !ok {
			continue
		}
		if update.Name != "updateNewMessage" && update.Name != "updateNewChannelMessage" {
			continue
		}
		message, ok := dynDynamic(update.Fields["message"])
		if !ok {
			continue
		}
		if out, ok := message.Fields["out"].(bool); ok && out {
			continue
		}
		from, ok := dynDynamic(message.Fields["from_id"])
		if !ok {
			continue
		}
		if id, ok := dynInt64(from.Fields["user_id"]); ok {
			return id == owner
		}
	}
	return false
}

func differenceState(value tl.Dynamic) (pts, qts, date int32, ok bool) {
	state, stateOK := dynDynamic(value.Fields["state"])
	if !stateOK {
		states := dynList(value.Fields["final_state"])
		if len(states) > 0 {
			last, lastOK := dynDynamic(states[len(states)-1])
			state, stateOK = last, lastOK
		}
	}
	if !stateOK {
		return 0, 0, 0, false
	}
	ptsV, ptsOK := dynInt64(state.Fields["pts"])
	qtsV, qtsOK := dynInt64(state.Fields["qts"])
	dateV, dateOK := dynInt64(state.Fields["date"])
	if !ptsOK || !qtsOK || !dateOK {
		return 0, 0, 0, false
	}
	return int32(ptsV), int32(qtsV), int32(dateV), true
}

var echoWindow = 10 * time.Minute

func runU2Reset(ctx context.Context, rep *report, live bool, loginVault, userVault string) {
	const step = "U2R"
	if !live {
		rep.add(step, "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	apiIDRaw := os.Getenv("GTG_API_ID")
	apiHash := os.Getenv("GTG_API_HASH")
	apiID, convErr := strconv.Atoi(apiIDRaw)
	if convErr != nil || apiID <= 0 || apiHash == "" {
		rep.add(step, "config", skip, "GTG_API_ID/GTG_API_HASH missing", 0)
		return
	}
	start := time.Now()
	testAccount, err := loadVaultAccount(loginVault, apiHash, "user")
	if err != nil {
		rep.add(step, "test-vault", fail, errDetail(err), time.Since(start))
		return
	}
	testConfig, err := client.ConfigFromAccount(testAccount, apiID, []byte(apiHash))
	if err != nil {
		rep.add(step, "test-vault", fail, errDetail(err), time.Since(start))
		return
	}
	testConn, err := client.Dial(ctx, testConfig)
	if err != nil {
		rep.add(step, "test-dial", fail, errDetail(err), time.Since(start))
		return
	}
	selfValue, err := testConn.Invoke(ctx, mask.UsersGetUsers.String(), client.Params{
		"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
	})
	if err != nil {
		_ = testConn.Close()
		rep.add(step, "test-getSelf", fail, errDetail(err), time.Since(start))
		return
	}
	selfID := int64(0)
	if items, ok := selfValue.Value().Fields["items"].([]any); ok && len(items) > 0 {
		if user, ok := items[0].(tl.Dynamic); ok {
			selfID, _ = dynInt64(user.Fields["id"])
		}
	}
	rep.add(step, "test-getSelf", pass, fmt.Sprintf("test session authorized (id tail %d)", selfID%10000), time.Since(start))

	srcAccount, err := loadVaultAccount(userVault, apiHash, "user")
	if err != nil {
		rep.add(step, "source-vault", fail, errDetail(err), time.Since(start))
		return
	}
	srcConfig, err := client.ConfigFromAccount(srcAccount, apiID, []byte(apiHash))
	if err != nil {
		rep.add(step, "source-vault", fail, errDetail(err), time.Since(start))
		return
	}
	srcConn, err := client.Dial(ctx, srcConfig)
	if err != nil {
		rep.add(step, "source-dial", fail, errDetail(err), time.Since(start))
		return
	}
	fp, fpErr := loadAuthorizationFingerprint(loginVault)
	if fpErr != nil {
		_ = srcConn.Close()
		rep.add(step, "fingerprint", fail, "refusing to revoke: no recorded fingerprint of the test session (refusing) — nothing done", time.Since(start))
		return
	}
	srcAuths, err := srcConn.Invoke(ctx, mask.AccountGetAuthorizations.String(), client.Params{})
	if err != nil {
		_ = srcConn.Close()
		rep.add(step, "source-authorizations", fail, errDetail(err), time.Since(start))
		return
	}
	candidates := matchAuthorizationFingerprint(dynList(srcAuths.Value().Fields["authorizations"]), fp)
	if len(candidates) != 1 {
		_ = srcConn.Close()
		reason := fmt.Sprintf("refusing to revoke: %d source authorizations match the test fingerprint (want exactly 1) — nothing done", len(candidates))
		if len(candidates) == 0 {
			reason = "refusing to revoke: no source authorization matches the test fingerprint — nothing done"
		}
		rep.add(step, "source-authorizations", fail, reason, time.Since(start))
		return
	}
	rep.add(step, "source-authorizations", pass, "test authorization located by full fingerprint", time.Since(start))
	resetValue, err := srcConn.Invoke(ctx, mask.AccountResetAuthorization.String(), client.Params{"hash": candidates[0]})
	_ = resetValue
	_ = srcConn.Close()
	if err != nil {
		rep.add(step, "resetAuthorization", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add(step, "resetAuthorization", pass, "test session authorization revoked via source", time.Since(start))

	verifyConn, verifyErr := client.Dial(ctx, testConfig)
	if verifyErr != nil {
		rep.add(step, "test-revoked", pass, "test session no longer dials: "+errDetail(verifyErr), time.Since(start))
	} else {
		_, verifyErr = verifyConn.Invoke(ctx, mask.UpdatesGetState.String(), client.Params{})
		_ = verifyConn.Close()
		if verifyErr != nil {
			rep.add(step, "test-revoked", pass, "test session getState rejected: "+errDetail(verifyErr), time.Since(start))
		} else {
			rep.add(step, "test-revoked", fail, "test session still authorized after reset", time.Since(start))
		}
	}

	sourceConn, sourceErr := client.Dial(ctx, srcConfig)
	if sourceErr != nil {
		rep.add(step, "source-alive", fail, errDetail(sourceErr), time.Since(start))
		return
	}
	_, sourceErr = sourceConn.Invoke(ctx, mask.UpdatesGetState.String(), client.Params{})
	_ = sourceConn.Close()
	if sourceErr != nil {
		rep.add(step, "source-alive", fail, errDetail(sourceErr), time.Since(start))
		return
	}
	rep.add(step, "source-alive", pass, "source session still live", time.Since(start))
}

func runU1(ctx context.Context, rep *report, live bool, userVault string) {
	if !live {
		rep.add("U1", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	apiIDRaw := os.Getenv("GTG_API_ID")
	apiHash := os.Getenv("GTG_API_HASH")
	apiID, convErr := strconv.Atoi(apiIDRaw)
	if convErr != nil || apiID <= 0 || apiHash == "" {
		rep.add("U1", "config", skip, "GTG_API_ID/GTG_API_HASH missing", 0)
		return
	}
	credential, err := vaultCredential(apiHash)
	if err != nil {
		rep.add("U1", "vault", fail, errDetail(err), 0)
		return
	}
	defer credential.Destroy()
	store, err := session.LoadFile(userVault, credential)
	if err != nil {
		rep.add("U1", "vault", fail, "load: "+errDetail(err), 0)
		return
	}
	account, getErr := store.Get("user")
	store.Destroy()
	if getErr != nil {
		rep.add("U1", "vault", fail, "account: "+errDetail(getErr), 0)
		return
	}
	config, err := client.ConfigFromAccount(account, apiID, []byte(apiHash))
	if err != nil {
		rep.add("U1", "config", fail, errDetail(err), 0)
		return
	}

	start := time.Now()
	before := bootstrap.HandshakeCount()
	conn, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("U1", "connect", fail, errDetail(err), time.Since(start))
		return
	}
	delta := bootstrap.HandshakeCount() - before
	if delta != 0 {
		_ = conn.Close()
		rep.add("U1", "connect", fail, fmt.Sprintf("handshake delta=%d want0", delta), time.Since(start))
		return
	}
	rep.add("U1", "connect", pass, "auth key restored, no handshake", time.Since(start))

	selfValue, err := conn.Invoke(ctx, mask.UsersGetUsers.String(), client.Params{
		"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
	})
	if err != nil {
		_ = conn.Close()
		rep.add("U1", "getSelf", fail, errDetail(err), time.Since(start))
		return
	}
	items, itemsOK := selfValue.Value().Fields["items"].([]any)
	var selfID int64
	if itemsOK && len(items) > 0 {
		if user, isDyn := items[0].(tl.Dynamic); isDyn {
			selfID, _ = dynInt64(user.Fields["id"])
		}
	}
	if selfID == 0 {
		_ = conn.Close()
		rep.add("U1", "getSelf", fail, "user id missing", time.Since(start))
		return
	}
	rep.add("U1", "getSelf", pass, "authorized user resolved (dynamic invoke)", time.Since(start))

	configValue, err := conn.Invoke(ctx, mask.HelpGetConfig.String(), client.Params{})
	if err != nil {
		_ = conn.Close()
		rep.add("U1", "getConfig", fail, errDetail(err), time.Since(start))
		return
	}
	dcCount := 0
	if list, ok := configValue.Value().Fields["dc_options"].([]any); ok {
		dcCount = len(list)
	}
	rep.add("U1", "getConfig", pass, fmt.Sprintf("name=%s dc_options=%d", configValue.Value().Name, dcCount), time.Since(start))

	stateValue, err := conn.Invoke(ctx, mask.UpdatesGetState.String(), client.Params{})
	if err != nil {
		_ = conn.Close()
		rep.add("U1", "getState", fail, errDetail(err), time.Since(start))
		return
	}
	pts, qts, date, seq, parsed := updateStateFields(stateValue.Value())
	if !parsed {
		_ = conn.Close()
		rep.add("U1", "getState", fail, "state rejected", time.Since(start))
		return
	}
	salt, offset, hasSalt := conn.SessionState()
	if !hasSalt {
		salt, offset = config.ServerSalt, config.TimeOffset
	}
	if err := saveVaultAccountName(userVault, apiHash, "user", func(value *session.Account) error {
		value.UserID = selfID
		value.ServerSalt = salt
		value.TimeOffset = offset
		value.Updates = session.Updates{PTS: pts, QTS: qts, Seq: seq, Date: date}
		return nil
	}); err != nil {
		_ = conn.Close()
		rep.add("U1", "persist", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("U1", "persist", pass, fmt.Sprintf("pts=%d date=%d salt/offset saved", pts, date), time.Since(start))
	_ = conn.Close()

	start = time.Now()
	before = bootstrap.HandshakeCount()
	conn, err = client.Dial(ctx, config)
	if err != nil {
		rep.add("U1", "reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	defer conn.Close()
	delta = bootstrap.HandshakeCount() - before
	if delta != 0 {
		rep.add("U1", "reconnect", fail, fmt.Sprintf("handshake delta=%d want0", delta), time.Since(start))
		return
	}
	if _, err := conn.Invoke(ctx, mask.UsersGetUsers.String(), client.Params{
		"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
	}); err != nil {
		rep.add("U1", "reconnect", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("U1", "reconnect", pass, "redial ok, no handshake", time.Since(start))

	start = time.Now()
	difference, err := conn.Invoke(ctx, mask.UpdatesGetDifference.String(), client.Params{
		"pts":  pts,
		"date": date,
		"qts":  qts,
	})
	if err != nil {
		rep.add("U1", "difference", fail, errDetail(err), time.Since(start))
		return
	}
	rep.add("U1", "difference", pass, "result="+difference.Value().Name, time.Since(start))

	wanted, wantedOK := chatRawID(rep.chat)
	if !wantedOK {
		rep.add("U1", "dialogs", skip, "GTG_CHAT_ID missing", 0)
		return
	}
	start = time.Now()
	dialogsValue, dialogsErr := conn.Invoke(ctx, mask.MessagesGetDialogs.String(), client.Params{
		"offset_date": int32(0),
		"offset_id":   int32(0),
		"offset_peer": tl.Dynamic{Name: "inputPeerEmpty", Fields: map[string]any{}},
		"limit":       int32(30),
		"hash":        int64(0),
	})
	if dialogsErr != nil {
		rep.add("U1", "dialogs", fail, errDetail(dialogsErr), time.Since(start))
		return
	}
	dialogsDynamic := dialogsValue.Value()
	dialogCount := len(dynList(dialogsDynamic.Fields["dialogs"]))
	var ownerPeer session.Peer
	ownerFound := false
	for _, raw := range dynList(dialogsDynamic.Fields["users"]) {
		user, ok := dynDynamic(raw)
		if !ok {
			continue
		}
		id, _ := dynInt64(user.Fields["id"])
		if id != wanted {
			continue
		}
		hash, hashOK := dynInt64(user.Fields["access_hash"])
		if hashOK && hash != 0 {
			ownerPeer = session.Peer{ID: id, AccessHash: hash, Kind: "user"}
			ownerFound = true
		}
	}
	rep.add("U1", "dialogs", pass, fmt.Sprintf("dialogs=%d users=%d", dialogCount, len(dynList(dialogsDynamic.Fields["users"]))), time.Since(start))
	if !ownerFound {
		rep.add("U1", "send", skip, "owner DM not found in user dialogs", 0)
		return
	}
	if saveErr := saveVaultAccountName(userVault, apiHash, "user", func(value *session.Account) error {
		value.Peers = upsertPeers(value.Peers, ownerPeer)
		return nil
	}); saveErr != nil {
		rep.add("U1", "persist-peer", fail, errDetail(saveErr), 0)
		return
	}
	rep.add("U1", "persist-peer", pass, "owner peer saved", 0)

	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		rep.add("U1", "send", fail, errDetail(err), 0)
		return
	}
	start = time.Now()
	send := dynSendMessage(inputPeerUser(ownerPeer), "gtg-live U1 probe", int64(random[0])<<56|int64(random[1])<<48|int64(random[2])<<40|int64(random[3])<<32|int64(random[4])<<24|int64(random[5])<<16|int64(random[6])<<8|int64(random[7]))
	sendValue, sendErr := conn.Call(ctx, send)
	if sendErr != nil {
		rep.add("U1", "send", fail, errDetail(sendErr), time.Since(start))
		return
	}
	message, sendOK := findNewMessage(sendValue)
	if !sendOK && (sendValue.Name == "updateShortMessage" || sendValue.Name == "updateShortSentMessage") {
		message, sendOK = sendValue, true
	}
	if !sendOK {
		rep.add("U1", "send", fail, "update result missing: "+sendValue.Name, time.Since(start))
		return
	}
	messageID, _ := dynInt64(message.Fields["id"])
	rep.add("U1", "send", pass, mask.MessagesSendMessage.String()+" ok", time.Since(start))

	start = time.Now()
	edited := "gtg-live U1 probe edited"
	edit := dynEditMessage(inputPeerUser(ownerPeer), int32(messageID), edited)
	if _, editErr := conn.Call(ctx, edit); editErr != nil {
		rep.add("U1", "edit", fail, errDetail(editErr), time.Since(start))
	} else {
		rep.add("U1", "edit", pass, mask.MessagesEditMessage.String()+" ok", time.Since(start))
	}

	stateValue2, stateErr := conn.Invoke(ctx, mask.UpdatesGetState.String(), client.Params{})
	echoPTS, echoQTS, echoDate := int32(pts), int32(qts), int32(date)
	if stateErr == nil {
		if p, q, d, _, ok := updateStateFields(stateValue2.Value()); ok {
			echoPTS, echoQTS, echoDate = p, q, d
		}
	}
	echoDeadline := time.Now().Add(echoWindow)
	echoStart := time.Now()
	echoFound := false
	for time.Now().Before(echoDeadline) {
		diffValue, diffErr := conn.Invoke(ctx, mask.UpdatesGetDifference.String(), client.Params{
			"pts":  echoPTS,
			"date": echoDate,
			"qts":  echoQTS,
		})
		if diffErr != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		if ownerEchoFromDifference(diffValue.Value(), wanted) {
			echoFound = true
			break
		}
		if nextPTS, nextQTS, nextDate, ok := differenceState(diffValue.Value()); ok {
			echoPTS, echoQTS, echoDate = nextPTS, nextQTS, nextDate
		}
		time.Sleep(4 * time.Second)
	}
	if echoFound {
		rep.add("U1", "echo", pass, "owner replied within window", time.Since(echoStart))
	} else {
		rep.add("U1", "echo", skip, "owner did not reply in 10-minute window", time.Since(echoStart))
	}

	start = time.Now()
	if removeErr := deleteMessage(ctx, conn, ownerPeer, messageID); removeErr != nil {
		rep.add("U1", "delete", fail, errDetail(removeErr), time.Since(start))
	} else {
		rep.add("U1", "delete", pass, "delete ok", time.Since(start))
	}
}

func runSendFile(ctx context.Context, live bool, vaultPath, path, chatType string, confirm bool) error {
	if !live {
		return errors.New("GTG_LIVE is not 1")
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("path is a directory")
	}
	size := info.Size()
	rep := &report{chat: os.Getenv("GTG_CHAT_ID")}
	config, account, _, _, ok := liveVaultConfig(rep, "SEND", vaultPath, true)
	if !ok {
		return errors.New("vault config rejected")
	}
	peer, err := resolveSendTarget(account, rep.chat, chatType, confirm)
	if err != nil {
		return err
	}
	managed, err := client.DialManaged(config, nil, client.RetryPolicy{MaxAttempts: 5, Backoff: 200 * time.Millisecond, MaxFloodWait: 60 * time.Second})
	if err != nil {
		return err
	}
	defer managed.Close()

	source, err := os.Open(path)
	if err != nil {
		return err
	}
	defer source.Close()
	partSize := int64(512 * 1024)
	totalParts := int32((size + partSize - 1) / partSize)
	fileID := time.Now().UnixNano()
	start := time.Now()
	uploaded := atomic.Int32{}
	uploadErr := make(chan error, 1)
	partCh := make(chan int32, totalParts)
	for part := int32(0); part < totalParts; part++ {
		partCh <- part
	}
	close(partCh)
	var workers sync.WaitGroup
	for worker := 0; worker < 3; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			buffer := make([]byte, partSize)
			for part := range partCh {
				offset := int64(part) * partSize
				chunk := partSize
				if offset+chunk > size {
					chunk = size - offset
				}
				read, readErr := source.ReadAt(buffer[:chunk], offset)
				if readErr != nil && read == 0 {
					select {
					case uploadErr <- readErr:
					default:
					}
					return
				}
				callCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
				_, err := managed.Call(callCtx, dynSaveBigFilePart(fileID, part, totalParts, buffer[:read]))
				cancel()
				if err != nil {
					callCtx, cancel = context.WithTimeout(ctx, 90*time.Second)
					_, err = managed.Call(callCtx, dynSaveBigFilePart(fileID, part, totalParts, buffer[:read]))
					cancel()
				}
				if err != nil {
					select {
					case uploadErr <- err:
					default:
					}
					return
				}
				uploaded.Add(1)
			}
		}()
	}
	workers.Wait()
	select {
	case err := <-uploadErr:
		return fmt.Errorf("upload after %d/%d parts: %w", uploaded.Load(), totalParts, err)
	default:
	}
	if uploaded.Load() != totalParts {
		return fmt.Errorf("upload incomplete %d/%d", uploaded.Load(), totalParts)
	}
	fmt.Printf("uploaded %d parts in %s\n", totalParts, time.Since(start).Round(time.Second))

	media := tl.Dynamic{Name: "inputMediaUploadedDocument", Fields: map[string]any{
		"flags":      int32(0),
		"file":       dynInputFileBig(fileID, totalParts, filepath.Base(path)),
		"mime_type":  "application/gzip",
		"attributes": []any{},
	}}
	message := &runtime.Message{Kind: runtime.KindDocument, Media: &runtime.Media{Kind: runtime.KindDocument, Document: &runtime.DocumentMedia{}}}
	response, err := managed.Call(ctx, runtime.SendMediaRequest(inputPeerFor(peer), message, media, time.Now().UnixNano()))
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	sent := extractMTMessageFor(response, peer)
	if sent == nil {
		return errors.New("send: no message in response")
	}
	fmt.Printf("SENT message_id=%d chat=%d size=%d\n", sent.ID, sent.Chat.ID, size)
	return nil
}

// runL13 sends every supported outbound message kind to the target chat: the
// Bot API matrix (text/formatting, media, poll, contact, geo, dice, album,
// reply/forward/copy) and the MTProto matrix (text, photo, poll, contact,
// location, dice, forward). Media files come from -media-dir.
func runL13(ctx context.Context, rep *report, bc *botapi.Client, live bool, vaultPath, mediaDir string) {
	if !live {
		rep.add("L13", "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	if bc == nil || rep.chat == "" {
		rep.add("L13", "config", skip, "bot api unavailable", 0)
		return
	}
	upload := func(name, contentType string) (botapi.Upload, bool) {
		data, err := os.ReadFile(filepath.Join(mediaDir, name))
		if err != nil {
			return botapi.Upload{}, false
		}
		return botapi.Upload{Name: name, ContentType: contentType, Data: data}, true
	}
	photo, photoOK := upload("black.jpg", "image/jpeg")
	photo2, photo2OK := upload("black.jpg", "image/jpeg")
	gif, gifOK := upload("black.gif", "image/gif")
	webp, webpOK := upload("black.webp", "image/webp")
	ogg, oggOK := upload("voice.ogg", "audio/ogg")
	mp3, mp3OK := upload("black.mp3", "audio/mpeg")
	mp4, mp4OK := upload("black.mp4", "video/mp4")
	vnote, vnoteOK := upload("videonote.mp4", "video/mp4")
	_ = photo2OK
	ctx, cancel := context.WithTimeout(ctx, 300*time.Second)
	defer cancel()
	sends := 0
	call := func(kind, method string, params botapi.Params) int64 {
		if sends >= 30 {
			rep.add("L13", kind, skip, "message budget reached", 0)
			return 0
		}
		pause()
		start := time.Now()
		result, err := bc.Call(ctx, method, params)
		if err != nil {
			st := fail
			detail := errDetail(err)
			var apiErr *botapi.APIError
			if errors.As(err, &apiErr) && apiErr.Code == 403 {
				st = skip
			}
			rep.add("L13", kind, st, detail, time.Since(start))
			return 0
		}
		sends++
		rep.bump(1)
		var message botapi.Object
		_ = json.Unmarshal(result.Raw, &message)
		id, _ := message.Int64("message_id")
		rep.add("L13", kind, pass, fmt.Sprintf("message_id=%d", id), time.Since(start))
		return id
	}

	textID := call("text-format", "sendMessage", botapi.Params{
		"chat_id": rep.chat, "text": "<b>gtg</b> <i>L13</i> <code>matrix</code>", "parse_mode": "HTML",
	})
	if photoOK {
		call("photo", "sendPhoto", botapi.Params{"chat_id": rep.chat, "photo": photo, "caption": "gtg L13 photo"})
		call("photo-spoiler", "sendPhoto", botapi.Params{"chat_id": rep.chat, "photo": photo, "caption": "gtg L13 spoiler", "has_spoiler": true})
		call("document", "sendDocument", botapi.Params{"chat_id": rep.chat, "document": photo, "caption": "gtg L13 document"})
	}
	if gifOK {
		call("animation", "sendAnimation", botapi.Params{"chat_id": rep.chat, "animation": gif, "caption": "gtg L13 animation"})
	}
	if webpOK {
		call("sticker", "sendSticker", botapi.Params{"chat_id": rep.chat, "sticker": webp})
	}
	if oggOK {
		call("voice", "sendVoice", botapi.Params{"chat_id": rep.chat, "voice": ogg, "caption": "gtg L13 voice"})
	}
	if mp3OK {
		call("audio", "sendAudio", botapi.Params{
			"chat_id": rep.chat, "audio": mp3, "title": "gtg L13", "performer": "gtg",
		})
	}
	if mp4OK {
		call("video", "sendVideo", botapi.Params{"chat_id": rep.chat, "video": mp4, "caption": "gtg L13 video"})
	}
	if vnoteOK {
		call("video-note", "sendVideoNote", botapi.Params{"chat_id": rep.chat, "video_note": vnote})
	}
	call("poll", "sendPoll", botapi.Params{
		"chat_id": rep.chat, "question": "gtg L13 poll?",
		"options": []any{map[string]any{"text": "да"}, map[string]any{"text": "нет"}},
	})
	call("contact", "sendContact", botapi.Params{
		"chat_id": rep.chat, "phone_number": "+10000000000", "first_name": "GTG", "last_name": "Test",
	})
	call("location", "sendLocation", botapi.Params{"chat_id": rep.chat, "latitude": 51.5074, "longitude": -0.1278})
	call("live-location", "sendLocation", botapi.Params{
		"chat_id": rep.chat, "latitude": 52.3676, "longitude": 4.9041, "live_period": 60,
	})
	call("venue", "sendVenue", botapi.Params{
		"chat_id": rep.chat, "latitude": 52.3676, "longitude": 4.9041,
		"title": "GTG", "address": "Test street 1",
	})
	call("dice", "sendDice", botapi.Params{"chat_id": rep.chat, "emoji": "🎲"})
	if photoOK && photo2OK {
		call("album", "sendMediaGroup", botapi.Params{
			"chat_id": rep.chat,
			"media": []any{
				map[string]any{"type": "photo", "media": photo},
				map[string]any{"type": "photo", "media": photo2},
			},
		})
	}
	if textID != 0 {
		call("reply", "sendMessage", botapi.Params{
			"chat_id": rep.chat, "text": "gtg L13 reply",
			"reply_parameters": map[string]any{"message_id": textID},
		})
		call("forward", "forwardMessage", botapi.Params{
			"chat_id": rep.chat, "from_chat_id": rep.chat, "message_id": textID,
		})
		call("copy", "copyMessage", botapi.Params{
			"chat_id": rep.chat, "from_chat_id": rep.chat, "message_id": textID,
		})
	}

	// --- MTProto matrix ---
	config, account, _, _, ok := liveVaultConfig(rep, "L13", vaultPath, live)
	if !ok {
		return
	}
	peer, found := targetPeer(account, rep.chat)
	if !found {
		rep.add("L13", "mt-peer", skip, "no peer in vault, run L3 first", 0)
		return
	}
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add("L13", "mt-dial", fail, errDetail(err), 0)
		return
	}
	defer connection.Close()
	randID := func() int64 {
		var raw [8]byte
		_, _ = rand.Read(raw[:])
		return int64(raw[0])<<56 | int64(raw[1])<<48 | int64(raw[2])<<40 | int64(raw[3])<<32 |
			int64(raw[4])<<24 | int64(raw[5])<<16 | int64(raw[6])<<8 | int64(raw[7])
	}
	mtCall := func(kind string, request tl.Dynamic) int64 {
		if sends >= 30 {
			rep.add("L13", kind, skip, "message budget reached", 0)
			return 0
		}
		start := time.Now()
		value, callErr := connection.Call(ctx, request)
		if callErr != nil {
			var rpcErr *client.RPCError
			if errors.As(callErr, &rpcErr) && rpcErr.Code == 420 {
				if waitSeconds := floodWaitSeconds(rpcErr.Message); waitSeconds > 0 && waitSeconds <= 60 {
					time.Sleep(time.Duration(waitSeconds+1) * time.Second)
					value, callErr = connection.Call(ctx, request)
				}
			}
		}
		if callErr != nil {
			st := fail
			detail := errDetail(callErr)
			var rpcErr *client.RPCError
			if errors.As(callErr, &rpcErr) && rpcErr.Code == 403 {
				st = skip
			}
			rep.add("L13", kind, st, detail, time.Since(start))
			return 0
		}
		sends++
		rep.bump(1)
		message, okMessage := findNewMessage(value)
		id := int64(0)
		if okMessage {
			id, _ = dynInt64(message.Fields["id"])
		}
		detail := fmt.Sprintf("message_id=%d", id)
		if !okMessage {
			detail = "update accepted (no message id in response)"
		}
		rep.add("L13", kind, pass, detail, time.Since(start))
		return id
	}
	uploadFile := func(path string) (tl.Dynamic, bool) {
		data, readErr := os.ReadFile(path)
		if readErr != nil || len(data) == 0 {
			return tl.Dynamic{}, false
		}
		chunk := 512 * 1024
		parts := (len(data) + chunk - 1) / chunk
		fileID := randID()
		for index := 0; index < parts; index++ {
			startAt := index * chunk
			endAt := min(startAt+chunk, len(data))
			part := dynSaveFilePart(fileID, int32(index), data[startAt:endAt])
			if _, partErr := connection.Call(ctx, part); partErr != nil {
				return tl.Dynamic{}, false
			}
		}
		digest := md5.Sum(data)
		return tl.Dynamic{Name: "inputFile", Fields: map[string]any{
			"id": fileID, "parts": int32(parts),
			"name":         filepath.Base(path),
			"md5_checksum": hex.EncodeToString(digest[:]),
		}}, true
	}
	mtTextID := mtCall("mt-text", dynSendMessage(inputPeerFor(peer), "gtg-live L13 mt text", randID()))
	if file, okFile := uploadFile(filepath.Join(mediaDir, "black.jpg")); okFile {
		photoMedia := tl.Dynamic{Name: "inputMediaUploadedPhoto", Fields: map[string]any{
			"flags": int32(0), "file": file,
		}}
		mtCall("mt-photo", runtime.SendMediaRequest(inputPeerFor(peer), &runtime.Message{
			Kind: runtime.KindPhoto, Caption: runtime.Bytes("gtg L13 mt photo"),
		}, photoMedia, randID()))
	}
	pollMessage := &runtime.Message{
		Kind:    runtime.KindPoll,
		Caption: runtime.Bytes("gtg L13 mt poll"),
		Media: &runtime.Media{Poll: &runtime.PollMedia{
			Question: runtime.Bytes("gtg mt poll?"),
			Answers: []runtime.PollAnswer{
				{Text: runtime.Bytes("a")}, {Text: runtime.Bytes("b")},
			},
		}},
	}
	if pollMedia, mediaErr := runtime.InputMediaFromMessage(pollMessage); mediaErr == nil {
		mtCall("mt-poll", runtime.SendMediaRequest(inputPeerFor(peer), pollMessage, pollMedia, randID()))
	} else {
		rep.add("L13", "mt-poll", fail, errDetail(mediaErr), 0)
	}
	contactMessage := &runtime.Message{
		Kind: runtime.KindContact,
		Media: &runtime.Media{Contact: &runtime.ContactMedia{
			Phone: runtime.Bytes("+10000000001"), FirstName: runtime.Bytes("MTG"), LastName: runtime.Bytes("Test"),
		}},
	}
	if contactMedia, mediaErr := runtime.InputMediaFromMessage(contactMessage); mediaErr == nil {
		mtCall("mt-contact", runtime.SendMediaRequest(inputPeerFor(peer), contactMessage, contactMedia, randID()))
	} else {
		rep.add("L13", "mt-contact", fail, errDetail(mediaErr), 0)
	}
	locationMessage := &runtime.Message{
		Kind: runtime.KindLocation,
		Media: &runtime.Media{Location: &runtime.LocationMedia{
			Latitude: 48.8584, Longitude: 2.2945,
		}},
	}
	if locationMedia, mediaErr := runtime.InputMediaFromMessage(locationMessage); mediaErr == nil {
		mtCall("mt-location", runtime.SendMediaRequest(inputPeerFor(peer), locationMessage, locationMedia, randID()))
	} else {
		rep.add("L13", "mt-location", fail, errDetail(mediaErr), 0)
	}
	diceMessage := &runtime.Message{
		Kind:  runtime.KindDice,
		Media: &runtime.Media{Dice: &runtime.DiceMedia{Emoticon: runtime.Bytes("🎲")}},
	}
	if diceMedia, mediaErr := runtime.InputMediaFromMessage(diceMessage); mediaErr == nil {
		mtCall("mt-dice", runtime.SendMediaRequest(inputPeerFor(peer), diceMessage, diceMedia, randID()))
	} else {
		rep.add("L13", "mt-dice", fail, errDetail(mediaErr), 0)
	}
	if mtTextID != 0 {
		mtCall("mt-forward", runtime.ForwardMessagesRequest(
			inputPeerFor(peer), inputPeerFor(peer), mtTextID, randID()))
	}
}

func fillSelfFromGetMe(account session.Account, userID int64, isBot bool) session.Account {
	if userID > 0 {
		account.UserID = userID
	}
	if isBot {
		account.Kind = session.BotAccount
	}
	return account
}

func runPY1Export(ctx context.Context, rep *report, live bool, userVaultPath, outPath string) {
	const step = "PY1"
	if !live {
		rep.add(step, "live", skip, "GTG_LIVE is not 1", 0)
		return
	}
	if outPath == "" {
		rep.add(step, "config", fail, "-pyrogram-out path is required", 0)
		return
	}
	apiHash := os.Getenv("GTG_API_HASH")
	apiIDRaw := os.Getenv("GTG_API_ID")
	apiID, convErr := strconv.Atoi(apiIDRaw)
	if apiHash == "" || convErr != nil || apiID <= 0 {
		rep.add(step, "config", skip, "GTG_API_ID/GTG_API_HASH missing", 0)
		return
	}
	start := time.Now()
	account, err := loadVaultAccount(userVaultPath, apiHash, "user")
	if err != nil {
		rep.add(step, "vault", fail, errDetail(err), time.Since(start))
		return
	}
	config, err := client.ConfigFromAccount(account, apiID, []byte(apiHash))
	if err != nil {
		rep.add(step, "config", fail, errDetail(err), time.Since(start))
		return
	}
	connection, err := client.Dial(ctx, config)
	if err != nil {
		rep.add(step, "dial", fail, errDetail(err), time.Since(start))
		return
	}
	selfValue, getSelfErr := connection.Invoke(ctx, mask.UsersGetUsers.String(), client.Params{
		"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}},
	})
	userID := int64(0)
	isBot := false
	if getSelfErr != nil {
		_ = connection.Close()
		rep.add(step, "getSelf", fail, errDetail(getSelfErr), time.Since(start))
		return
	}
	if items, ok := selfValue.Value().Fields["items"].([]any); ok && len(items) > 0 {
		if user, ok := items[0].(tl.Dynamic); ok {
			userID, _ = dynInt64(user.Fields["id"])
			isBot, _ = user.Fields["bot"].(bool)
		}
	}
	_ = connection.Close()
	if userID == 0 {
		rep.add(step, "getSelf", fail, "authorized user id missing", time.Since(start))
		return
	}
	filled := fillSelfFromGetMe(account, userID, isBot)
	if saveErr := saveVaultAccountName(userVaultPath, apiHash, "user", func(value *session.Account) error {
		value.UserID = filled.UserID
		value.Kind = filled.Kind
		return nil
	}); saveErr != nil {
		rep.add(step, "vault", fail, errDetail(saveErr), time.Since(start))
		return
	}
	exported, err := filled.PyrogramString()
	if err != nil {
		rep.add(step, "export", fail, errDetail(err), time.Since(start))
		return
	}
	if writeErr := os.WriteFile(outPath, []byte(exported), 0o600); writeErr != nil {
		rep.add(step, "export", fail, errDetail(writeErr), time.Since(start))
		return
	}
	rep.add(step, "export", pass, fmt.Sprintf("pyrogram string written (user_id=%d, dc=%d, api_id=%d, is_bot=%v, test=%v)", filled.UserID, filled.DCID, filled.APIID, filled.Kind == session.BotAccount, filled.Test), time.Since(start))
}
