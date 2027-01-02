The twelve JSONL records are synthetic wire fixtures created offline with
Telethon 1.46.0. Each input is a serialized Telegram Message. Each output
is the complete serialized messages.sendMedia request independently assembled
by Telethon for that message. The two sets exercise local forum replies and
external channel replies; each set covers static/live locations, venues, Live
Photos, videos with covers, and quizzes with reordered public vote results.

Run the checked-in fixtures:

    go test ./runtime -run '^TestTelethonRuntimeWireMediaOracle$'

Set GTG_RUNTIME_MEDIA_ORACLE to the path of a larger fixture file of the same
format to run additional pairs. Telegram login and network access are not used.

The `telethon-progressive-photo.hex` fixture contains a synthetic Telethon 1.46.0 Message with a progressive size (1200×700), a cached thumbnail and a smaller ordinary size. Its source bytes were independently decoded and re-encoded with GoYGram 2.0.0 using the layer-237 schema. No Telegram connection or credentials were used.

The cross-transport fixture pairs a native Telethon TL update with an equivalent Bot API JSON update and an independent expected message. Its nine families are text, pinned-message service, still photo, Live Photo, video, audio, voice, location, and poll. It covers edited/new messages and direct/nested forum threads. The Go test sends the JSON to a real loopback HTTP webhook; the TL bytes use the active schema and the same runtime router. The default fixture requires no Python installation, credentials, or network beyond loopback.

Regenerate explicitly with `python runtime/testdata/cross_transport_oracle.py runtime/testdata/cross-transport-237.jsonl` using Telethon 1.46.0 and GoYGram 2.0.0. Change `--seed` and `--rounds` and set `GTG_RUNTIME_CROSS_ORACLE` to test a larger generated fixture. The generator verifies each native byte string against the GoYGram codec before writing it.

For replay of checklist, poll-option, story and rich-text quote replies, run `python runtime/testdata/typed_media_oracle.py /tmp/gtg-media.jsonl --rounds 64` and set `GTG_RUNTIME_MEDIA_ORACLE=/tmp/gtg-media.jsonl` for the same Go test. Each round generates 16 different synthetic message-to-method pairs; Telethon builds both sides, GoYGram checks the constructor and method bytes independently, and Go decodes the original message and constructs the outgoing request. The generator needs the same pinned Python libraries as the cross-transport example; the GTG runtime has no Python dependency. This does not check Telegram server acceptance.
