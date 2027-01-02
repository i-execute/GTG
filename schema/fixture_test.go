package schema

import (
	"fmt"
	"hash/crc32"
	"strings"
)

type fixtureDecl struct {
	name   string
	fields string
	result string
	funct  bool
}

func fixtureLine(decl fixtureDecl) string {
	probe := fmt.Sprintf("%s#00000000 %s = %s", decl.name, strings.TrimSpace(decl.fields), decl.result)
	if strings.TrimSpace(decl.fields) == "" {
		probe = fmt.Sprintf("%s#00000000 = %s", decl.name, decl.result)
	}
	canonical, _, ok := canonicalDeclaration(probe)
	if !ok {
		panic("fixture canonical failed: " + probe)
	}
	id := crc32.ChecksumIEEE([]byte(canonical))
	line := fmt.Sprintf("%s#%08x", decl.name, id)
	if strings.TrimSpace(decl.fields) != "" {
		line += " " + strings.TrimSpace(decl.fields)
	}
	line += " = " + decl.result + ";"
	return line
}

func fixtureAPI(layer int, decls []fixtureDecl) []byte {
	var builder strings.Builder
	fmt.Fprintf(&builder, "// LAYER %d\n---types---\n", layer)
	for _, decl := range decls {
		if decl.funct {
			continue
		}
		builder.WriteString(fixtureLine(decl))
		builder.WriteByte('\n')
	}
	builder.WriteString("---functions---\n")
	for _, decl := range decls {
		if !decl.funct {
			continue
		}
		builder.WriteString(fixtureLine(decl))
		builder.WriteByte('\n')
	}
	return []byte(builder.String())
}

func fixtureMTProto() []byte {
	decls := []fixtureDecl{
		{name: "resPQ", fields: "nonce:int128 server_nonce:int128 pq:bytes fingerprints:Vector<long>", result: "ResPQ"},
		{name: "pqInnerData", fields: "pq:bytes p:bytes q:bytes nonce:int128 server_nonce:int128 new_nonce:int256", result: "P_Q_inner_data"},
		{name: "ping", fields: "ping_id:long", result: "Pong", funct: true},
		{name: "msgsAck", fields: "msg_ids:Vector<long>", result: "MsgsAck", funct: true},
	}
	var builder strings.Builder
	for _, decl := range decls {
		builder.WriteString(fixtureLine(decl))
		builder.WriteByte('\n')
	}
	return []byte(builder.String())
}

func baseFixtureDecls() []fixtureDecl {
	return []fixtureDecl{
		{name: "boolFalse", result: "Bool"},
		{name: "boolTrue", result: "Bool"},
		{name: "error", fields: "code:int text:string", result: "Error"},
		{name: "inputPeerSelf", result: "InputPeer"},
		{name: "inputPeerChat", fields: "chat_id:long", result: "InputPeer"},
		{name: "configSimple", fields: "date:int expires:int", result: "Config"},
		{name: "help.getConfig", result: "Config", funct: true},
		{name: "users.getUsers", fields: "id:Vector<InputUser>", result: "Vector<User>", funct: true},
		{name: "messages.sendMessage", fields: "peer:InputPeer message:string random_id:long", result: "Updates", funct: true},
	}
}

func fixtureBundle(layer int, decls []fixtureDecl) DesktopBundle {
	api := fixtureAPI(layer, decls)
	return DesktopBundle{
		API:     api,
		MTProto: fixtureMTProto(),
		Meta: DesktopMeta{
			Layer:  layer,
			Source: "fixture",
			Files:  map[string]DesktopFileMeta{},
		},
	}
}
