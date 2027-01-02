package runtime

import (
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestPollResultsJoinedByOpaqueOptionNotPosition(t *testing.T) {
	p := pollValue().(tl.Dynamic)
	options := p.Fields["answers"].([]any)
	options[0].(tl.Dynamic).Fields["option"] = []byte{31, 0, 254}
	options[1].(tl.Dynamic).Fields["option"] = []byte{0, 7}
	p.Fields["quiz"] = true
	p.Fields["public_voters"] = true
	results := retainedValue(t, "pollResults", map[string]any{"total_voters": int32(12), "results": []any{
		retainedValue(t, "pollAnswerVoters", map[string]any{"option": []byte{0, 7}, "voters": int32(9), "recent_voters": []any{}, "correct": true}),
		retainedValue(t, "pollAnswerVoters", map[string]any{"option": []byte{0xff}, "voters": int32(99), "recent_voters": []any{}}),
		retainedValue(t, "pollAnswerVoters", map[string]any{"option": []byte{31, 0, 254}, "voters": int32(3), "recent_voters": []any{}, "chosen": true}),
	}})
	m := retainedMessage(t, retainedValue(t, "messageMediaPoll", map[string]any{"poll": p, "results": results}), false)
	v := m.Poll()
	if v == nil || v.TotalVoters != 12 || len(v.Answers) != 2 || !v.Quiz || v.Anonymous || v.Answers[0].Voters != 3 || !v.Answers[0].Chosen || v.Answers[0].Correct || v.Answers[1].Voters != 9 || v.Answers[1].Chosen || !v.Answers[1].Correct {
		t.Fatalf("bad poll projection: %+v", v)
	}
}
func TestStoryAndQuizAcrossTransports(t *testing.T) {
	b := decodeBot(t, `{"message_id":12,"chat":{"id":2},"story":{"id":27,"chat":{"id":-1000000000044,"type":"channel"}}}`)
	n := retainedMessage(t, retainedValue(t, "messageMediaStory", map[string]any{"id": int32(27), "peer": retainedValue(t, "peerChannel", map[string]any{"channel_id": int64(44)})}), false)
	for _, m := range []*Message{b, n} {
		if v := m.Story(); v == nil || v.ID != 27 || v.PeerID != -1000000000044 {
			t.Errorf("story %+v", v)
		}
	}
	q := decodeBot(t, `{"message_id":13,"chat":{"id":2},"poll":{"id":"3","type":"quiz","is_anonymous":false,"allows_multiple_answers":true,"options":[{"text":"a"},{"text":"b"},{"text":"c"}],"question":"pick","correct_option_ids":[0,2],"total_voter_count":3}}`)
	p := q.Poll()
	if !p.Quiz || p.Anonymous || !p.Answers[0].Correct || p.Answers[1].Correct || !p.Answers[2].Correct {
		t.Errorf("quiz: %+v", p)
	}
}
