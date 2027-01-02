import json
import re
from pathlib import Path

from goygram import ext
from telethon.tl import types as T
from telethon.tl.functions.messages import SetInlineBotResultsRequest

schema = Path(__file__).resolve().parents[2] / "schema"
api = (schema / "builtin_api.tl").read_text()
layer = int(re.search(r"(?im)^\s*//\s*LAYER\s+(\d+)\s*$", api)[1])
ext.load_schema_tl(api, layer, (schema / "builtin_mtproto.tl").read_text())
article = T.InputBotInlineResult("id/7", "article", T.InputBotInlineMessageText("answer 💬"), title="result")
for personal in (False, True):
    for offset in ("", "page:42", "🧩" * 16):
        params = dict(query_id=-411, results=[article], cache_time=7)
        if personal:
            params["private"] = True
        if offset:
            params["next_offset"] = offset
        request = bytes(SetInlineBotResultsRequest(**params))
        params["results"] = [ext.deserialize_constructor(bytes(article))]
        assert ext.serialize_method("messages.setInlineBotResults", params) == request
        print(json.dumps(dict(personal=personal, offset=offset, wire=request.hex()), separators=(",", ":"), ensure_ascii=False))
