import argparse
import datetime
import hashlib
import json
import random
from pathlib import Path

from goygram import ext
from telethon.tl import types as T


def generate(seed, rounds, output):
    schema = Path(__file__).resolve().parents[2] / "schema"
    api = (schema / "builtin_api.tl").read_text()
    import re
    layer = int(re.search(r"(?im)^\s*//\s*LAYER\s+(\d+)\s*$", api)[1])
    ext.load_schema_tl(api, layer, (schema / "builtin_mtproto.tl").read_text())
    rng = random.Random(seed)
    date = datetime.datetime(2024, 1, 7, tzinfo=datetime.timezone.utc)
    kinds = ("text", "service", "photo", "live", "video", "audio", "voice", "location", "poll")
    with output.open("w", encoding="utf-8") as out:
        for i in range(rounds):
            for j, kind in enumerate(kinds):
                chat, sender = rng.randint(8, 99999), rng.randint(100001, 999999)
                topic, mid = rng.randint(4, 340), 1007 + i*len(kinds) + j
                ts, wid, hei = int(date.timestamp()), rng.choice((320, 720, 1280)), rng.choice((240, 512, 800))
                dur = rng.randint(1, 64)
                caption = rng.choice(("Ω😀", 'a"b', "line\nnext", "path\\x", "абв", "東京"))
                argument = dict(id=mid, peer_id=T.PeerChannel(chat), date=date, from_id=T.PeerUser(sender))
                rep = T.MessageReplyHeader(reply_to_msg_id=topic, forum_topic=True) if i%2==0 else T.MessageReplyHeader(reply_to_msg_id=mid-1, reply_to_top_id=topic, forum_topic=True)
                argument["reply_to"] = rep
                raw = dict(message_id=mid, date=ts, chat=dict(id=-1000000000000-chat, type="supergroup"), **{"from":dict(id=sender, first_name="User", is_bot=False)},message_thread_id=topic, is_topic_message=True)
                photo=T.Photo(71,99,b'photo',date,[T.PhotoSizeProgressive("w",wid,hei,[9,97,777]), T.PhotoSize("s",80,60,1300)],2)
                img=[dict(file_id="large",file_unique_id="u1",width=wid,height=hei),dict(file_id="small",file_unique_id="u2",width=80,height=60,file_size=1300)]
                file=dict(file_id="clip",file_unique_id="uc",width=wid,height=hei,duration=dur)
                doc=T.Document(21,62,b'file',date,"video/mp4",1234,2,[T.DocumentAttributeVideo(float(dur)+0.25,wid,hei)])
                if kind in ("text","service","location"):
                    text=caption if kind=="text" else ""
                else:
                    text=caption
                expected=dict(kind={"live":"photo"}.get(kind,kind),text=text,thread=topic,chat=raw["chat"]["id"],sender=sender,id=mid,date=ts)
                media=None
                if kind=="text": raw["text"]=text
                elif kind=="service": raw["pinned_message"]=dict(message_id=topic,date=ts,chat=raw["chat"]); argument["action"]=T.MessageActionPinMessage()
                elif kind=="location":
                    lon,lat=rng.uniform(-170,170),rng.uniform(-80,80)
                    media=T.MessageMediaGeo(T.GeoPoint(lon,lat,17));raw["location"]=dict(latitude=lat,longitude=lon);expected.update(lat=lat,lon=lon)
                elif kind=="poll":
                    poll=T.Poll(7,T.TextWithEntities("choose?",[]),[T.PollAnswer(T.TextWithEntities(q,[]),bytes([k])) for k,q in enumerate(("A","B"))],hash=1)
                    media=T.MessageMediaPoll(poll,T.PollResults());raw["poll"]=dict(id="7",question="choose?",type="regular",options=[dict(text="A",voter_count=0),dict(text="B",voter_count=0)],description=text)
                elif kind in ("photo","live"):
                    live=kind=="live"
                    media=T.MessageMediaPhoto(photo=photo, live_photo=live, video=doc if live else None,spoiler=True)
                    raw.update(photo=img,caption=caption,has_media_spoiler=True)
                    if live:raw["live_photo"]=file
                    expected.update(width=wid,height=hei,live=live,clipdur=dur if live else 0)
                elif kind=="video":
                    media=T.MessageMediaDocument(document=doc,video=True);raw.update(video=file,caption=caption);expected.update(width=wid,height=hei,duration=dur)
                else:
                    voice=kind=="voice"
                    doc=T.Document(21,62,b'file',date,"audio/ogg",1234,2,[T.DocumentAttributeAudio(dur,voice=voice)])
                    media=T.MessageMediaDocument(document=doc,voice=voice);raw.update({kind:dict(file_id="af",file_unique_id="au",duration=dur),"caption":caption});expected["duration"]=dur
                m=T.MessageService(**argument) if kind=="service" else T.Message(message=text,media=media,**argument)
                edited=(i+j)%3==0 and kind!="service"
                update=(T.UpdateEditChannelMessage if edited else T.UpdateNewChannelMessage)(m,1,1)
                expected["edited"]=edited
                b=bytes(update)
                dec=ext.deserialize_constructor(b)
                n=dec.pop("_")
                assert ext.serialize_constructor(n,dec)==b
                print(json.dumps(dict(expected=expected,native=b.hex(),bot={"update_id":mid,"edited_message" if edited else "message":raw}),ensure_ascii=True,separators=(",",":")),file=out)
    print(json.dumps(dict(seed=seed,pairs=rounds*len(kinds),sha256=hashlib.sha256(output.read_bytes()).hexdigest())))


if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("output",type=Path);p.add_argument("--rounds",type=int,default=3);p.add_argument("--seed",type=int,default=23712290)
    a=p.parse_args();generate(a.seed,a.rounds,a.output)
