import json
import re
from pathlib import Path

from goygram import ext
from telethon.tl import types as T
from telethon.tl.functions.messages import SendMessageRequest

here = Path(__file__).resolve().parent
schema = here.parents[1] / "schema"
api = (schema / "builtin_api.tl").read_text()
layer = int(re.search(r"(?im)^\s*//\s*LAYER\s+(\d+)\s*$", api)[1])
ext.load_schema_tl(api, layer, (schema / "builtin_mtproto.tl").read_text())
target = T.InputPeerChannel(22, 77)
entity = T.MessageEntityBold(1, 2)
fixed_random_id = 0x1A2B3C4D
for topic, mid in ((12, 0), (12, 32), (12, 12), (1, 0), (1, 32)):
    reply = None
    if mid or topic > 1:
        reply = T.InputReplyToMessage(mid or topic, top_msg_id=topic if mid and topic > 1 and mid != topic else None)
    request = SendMessageRequest(target, "A😀", random_id=fixed_random_id, reply_to=reply, entities=[entity])
    fields = dict(peer=ext.deserialize_constructor(bytes(target)), message="A😀", random_id=fixed_random_id, entities=[ext.deserialize_constructor(bytes(entity))])
    if reply is not None:
        fields["reply_to"] = ext.deserialize_constructor(bytes(reply))
    assert bytes(request) == ext.serialize_method("messages.sendMessage", fields)
    print(json.dumps(dict(topic=topic, message_id=mid, random_id=fixed_random_id, wire=bytes(request).hex()), separators=(",", ":")))
