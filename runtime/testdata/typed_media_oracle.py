import argparse
import datetime
import hashlib
import json
import random
import re
from pathlib import Path

from goygram import ext
from telethon.tl import types as T
from telethon.tl.functions.messages import SendMediaRequest


def checked_object(value):
    wire = bytes(value)
    decoded = ext.deserialize_constructor(wire)
    name = decoded["_"]
    assert ext.serialize_constructor(name, {k: v for k, v in decoded.items() if k != "_"}) == wire
    return decoded


def generate(path, rounds, seed, entity_variants=False):
    schema = Path(__file__).resolve().parents[2] / "schema"
    api = (schema / "builtin_api.tl").read_text()
    layer = int(re.search(r"(?im)^\s*//\s*LAYER\s+(\d+)\s*$", api)[1])
    ext.load_schema_tl(api, layer, (schema / "builtin_mtproto.tl").read_text())
    rng = random.Random(seed)
    date = datetime.datetime(2025, 1, 1, tzinfo=datetime.timezone.utc)
    target = T.InputPeerChannel(85, 1234)
    ext_target = T.InputPeerChannel(83, 77)
    pair_count = 0
    with path.open("w", encoding="utf-8") as out:
        for i in range(rounds):
            photo_id, doc_id = rng.randrange(1, 1 << 60), rng.randrange(1, 1 << 60)
            access = rng.randrange(1, 1 << 60)
            ref, dref = rng.randbytes(11), rng.randbytes(13)
            cap = rng.choice(("A😀B", "A😀乙", "Ж😀Z"))
            quote = rng.choice(("tiny", "東京", "цитата"))
            ent = [T.MessageEntityBold(1, 2)]
            rich = [T.TextBold(T.TextPlain(quote)), T.TextPlain("!")]
            if entity_variants:
                ent = [[T.MessageEntityDiffReplace(1, 2, "previous")], [T.MessageEntityDiffInsert(1, 2)], [T.MessageEntityDiffDelete(1, 2)], [T.MessageEntityUnknown(1, 2)]][i % 4]
            ttl = rng.choice((7, 45, 600, 2147483647))
            topic, mid = rng.randrange(3, 60), rng.randrange(901, 3011)
            opt = rng.randbytes(3)
            photo = T.Photo(photo_id, access, ref, date, [T.PhotoSize("m", 55, 33, 99)], 2)
            doc = T.Document(doc_id, access, dref, date, "video/mp4", 913, 2, [T.DocumentAttributeVideo(1.25, 30, 20)])
            p, d = T.InputPhoto(photo_id, access, ref), T.InputDocument(doc_id, access, dref)
            options = [T.PollAnswer(T.TextWithEntities(x, []), y) for x, y in (("x", b"x"), ("y", b"y"))]
            poll = T.Poll(5, T.TextWithEntities("choose?", []), options, hash=3, quiz=True)
            result = T.PollResults(results=[T.PollAnswerVoters(b"y", correct=True, voters=2, recent_voters=[]), T.PollAnswerVoters(b"x", voters=8, recent_voters=[])], solution=quote, solution_entities=[])
            media = (
                ("live", T.MessageMediaPhoto(photo=photo, spoiler=True, live_photo=True, video=doc, ttl_seconds=ttl), T.InputMediaPhoto(p, spoiler=True, live_photo=True, video=d, ttl_seconds=ttl)),
                ("video", T.MessageMediaDocument(document=doc, video=True, video_cover=photo, video_timestamp=7, ttl_seconds=ttl), T.InputMediaDocument(d, video_cover=p, video_timestamp=7, ttl_seconds=ttl)),
                ("quiz", T.MessageMediaPoll(poll, result), T.InputMediaPoll(poll, correct_answers=[1], solution=quote, solution_entities=[])),
                ("dice", T.MessageMediaDice(1, "🎲"), T.InputMediaDice("🎲")),
            )
            replies = (
                ("topic-post", T.MessageReplyHeader(reply_to_msg_id=topic, forum_topic=True), T.InputReplyToMessage(topic)),
                ("topic-reply", T.MessageReplyHeader(reply_to_msg_id=mid, reply_to_top_id=topic, forum_topic=True), T.InputReplyToMessage(mid, top_msg_id=topic)),
                ("topic-general", T.MessageReplyHeader(reply_to_msg_id=mid, reply_to_top_id=1, forum_topic=True), T.InputReplyToMessage(mid)),
                ("local-checklist", T.MessageReplyHeader(reply_to_msg_id=mid, todo_item_id=topic), T.InputReplyToMessage(mid, todo_item_id=topic)),
                ("external-option", T.MessageReplyHeader(reply_to_msg_id=mid, reply_to_peer_id=T.PeerChannel(83), poll_option=opt), T.InputReplyToMessage(mid, reply_to_peer_id=ext_target, poll_option=opt)),
                ("story", T.MessageReplyStoryHeader(T.PeerChannel(83), mid), T.InputReplyToStory(ext_target, mid)),
                ("rich", T.MessageReplyHeader(reply_to_msg_id=mid, quote_rich=rich), T.InputReplyToMessage(mid, quote_rich=rich)),
            )
            for kind, original, converted in media:
                for mode, header, reply in replies:
                    above, silent = rng.choice((True, False)), rng.choice((True, False))
                    rid = rng.randrange(1, 1 << 62)
                    msg = T.Message(mid+1, T.PeerChannel(85), date, cap, media=original, reply_to=header, entities=ent, silent=silent, invert_media=above)
                    checked_object(msg)
                    send = SendMediaRequest(target, converted, cap, reply_to=reply, random_id=rid, entities=ent, silent=silent, invert_media=above)
                    fields = dict(peer=checked_object(target), media=checked_object(converted), message=cap, random_id=rid, reply_to=checked_object(reply), entities=[checked_object(x) for x in ent], silent=silent, invert_media=above)
                    assert ext.serialize_method("messages.sendMedia", fields) == bytes(send)
                    print(json.dumps(dict(case=f"{kind}/{mode}", i=i, random_id=rid, input=bytes(msg).hex(), output=bytes(send).hex()), separators=(",", ":")), file=out)
                    pair_count += 1
    print(json.dumps(dict(seed=seed, pairs=pair_count, sha256=hashlib.sha256(path.read_bytes()).hexdigest())))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("output", type=Path)
    parser.add_argument("--rounds", default=1, type=int)
    parser.add_argument("--seed", default=2381230, type=int)
    parser.add_argument("--entity-variants", action="store_true")
    args = parser.parse_args()
    generate(args.output, args.rounds, args.seed, args.entity_variants)
