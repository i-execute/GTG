# Entities

The entity cache ingests validated data and builds input peers from known entities. Broad identifier resolution and network-backed discovery are outside the verified scope.

## Addressing peers

MTProto user, basic-group and channel IDs are separate namespaces. A user, a group and a channel can all have ID 42. The cache keeps three independent records, including independent access hashes and usernames.

| Input | Method | Interpretation |
| --- | --- | --- |
| Bot API dialog ID | `PeerByMarkedID(id)` or `GetMarkedID(id)` | `42` is a user, `-42` a basic group, `-1000000000042` a channel |
| MTProto kind and raw ID | `GetKind(entities.Channel, 42)` | Only the specified kind may match |
| Raw channel or marked channel ID | `ChannelByID(id)` | A channel only, even when a user shares its numeric ID |
| Unqualified positive ID | `ResolveID(id)` | Returns `ErrAmbiguousPeer` on multiple matches, `ErrPeerNotFound` on no match |
| Username | `ResolveUsername(name)` on the cache | Matching is case-insensitive; a conflicting cached username returns `ErrAmbiguousPeer` |

Legacy `GetID` and `PeerByID` still accept a unique raw ID or a marked negative ID; ambiguity returns false. Use `DeleteKind` to remove one known record. `Delete` does nothing for an ambiguous raw ID. Store/load keeps the existing JSON format with one entry per kind and ID. Pre-existing records can be loaded; records already overwritten by an older cache cannot be recovered from that snapshot.

When a peer is known only via a Telegram `min` record, its hash is not a general-purpose send credential. The cache will not build a normal input peer from it. Supply a full entity or, where available to the caller, use Telegram’s message context and an `input*FromMessage` constructor. Secret chats are not treated as channels; monoforums use the channel namespace.

References: [Telegram dialog IDs](https://core.telegram.org/api/bots/ids), [Telegram min constructors](https://core.telegram.org/api/min).
