package updates

import "fmt"

type HistoryGap struct {
	ChannelID int64
	HavePTS   int
	ServerPTS int
}

func (g *HistoryGap) Error() string {
	if g.ChannelID == 0 {
		return fmt.Sprintf("gtg: account history truncated (pts %d -> %d)", g.HavePTS, g.ServerPTS)
	}
	return fmt.Sprintf("gtg: channel %d history truncated (pts %d -> %d)", g.ChannelID, g.HavePTS, g.ServerPTS)
}

func (g *HistoryGap) Unwrap() error { return ErrDifference }

func historyGap(id int64, have int, raw any) error {
	n, ok := telegramInt(raw)
	if !ok || n <= 0 || n < have {
		return ErrTelegramDifference
	}
	return &HistoryGap{ChannelID: id, HavePTS: have, ServerPTS: n}
}
