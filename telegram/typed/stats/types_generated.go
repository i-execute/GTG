package stats

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedStatsBroadcastStats interface {
	core.Value
	isBoxedStatsBroadcastStats()
}
type BoxedStatsMegagroupStats interface {
	core.Value
	isBoxedStatsMegagroupStats()
}
type BoxedStatsMessageStats interface {
	core.Value
	isBoxedStatsMessageStats()
}
type BoxedStatsPollStats interface {
	core.Value
	isBoxedStatsPollStats()
}
type BoxedStatsPublicForwards interface {
	core.Value
	isBoxedStatsPublicForwards()
}
type BoxedStatsStoryStats interface {
	core.Value
	isBoxedStatsStoryStats()
}

type ConstructorStatsBroadcastStats_396CA5FC struct {
	FPeriod1                        core.Value
	FFollowers2                     core.Value
	FViewsPerPost3                  core.Value
	FSharesPerPost4                 core.Value
	FReactionsPerPost5              core.Value
	FViewsPerStory6                 core.Value
	FSharesPerStory7                core.Value
	FReactionsPerStory8             core.Value
	FEnabledNotifications9          core.Value
	FGrowthGraph10                  core.Value
	FFollowersGraph11               core.Value
	FMuteGraph12                    core.Value
	FTopHoursGraph13                core.Value
	FInteractionsGraph14            core.Value
	FIvInteractionsGraph15          core.Value
	FViewsBySourceGraph16           core.Value
	FNewFollowersBySourceGraph17    core.Value
	FLanguagesGraph18               core.Value
	FReactionsByEmotionGraph19      core.Value
	FStoryInteractionsGraph20       core.Value
	FStoryReactionsByEmotionGraph21 core.Value
	FRecentPostsInteractions22      []core.Value
}

func (*ConstructorStatsBroadcastStats_396CA5FC) TLID() uint32                { return 0x396ca5fc }
func (*ConstructorStatsBroadcastStats_396CA5FC) TLName() string              { return "stats.broadcastStats" }
func (*ConstructorStatsBroadcastStats_396CA5FC) isBoxedStatsBroadcastStats() {}
func NewConstructorStatsBroadcastStats_396CA5FC() *ConstructorStatsBroadcastStats_396CA5FC {
	return &ConstructorStatsBroadcastStats_396CA5FC{}
}

type MethodStatsGetBroadcastStats_AB42441A struct {
	FFlags1   uint32
	FDark2    bool
	FChannel3 core.Value
}

func (*MethodStatsGetBroadcastStats_AB42441A) TLID() uint32   { return 0xab42441a }
func (*MethodStatsGetBroadcastStats_AB42441A) TLName() string { return "stats.getBroadcastStats" }
func NewMethodStatsGetBroadcastStats_AB42441A() *MethodStatsGetBroadcastStats_AB42441A {
	return &MethodStatsGetBroadcastStats_AB42441A{}
}

type MethodStatsGetMegagroupStats_DCDF8607 struct {
	FFlags1   uint32
	FDark2    bool
	FChannel3 core.Value
}

func (*MethodStatsGetMegagroupStats_DCDF8607) TLID() uint32   { return 0xdcdf8607 }
func (*MethodStatsGetMegagroupStats_DCDF8607) TLName() string { return "stats.getMegagroupStats" }
func NewMethodStatsGetMegagroupStats_DCDF8607() *MethodStatsGetMegagroupStats_DCDF8607 {
	return &MethodStatsGetMegagroupStats_DCDF8607{}
}

type MethodStatsGetMessagePublicForwards_5F150144 struct {
	FChannel1 core.Value
	FMsgId2   int32
	FOffset3  core.String
	FLimit4   int32
}

func (*MethodStatsGetMessagePublicForwards_5F150144) TLID() uint32 { return 0x5f150144 }
func (*MethodStatsGetMessagePublicForwards_5F150144) TLName() string {
	return "stats.getMessagePublicForwards"
}
func NewMethodStatsGetMessagePublicForwards_5F150144() *MethodStatsGetMessagePublicForwards_5F150144 {
	return &MethodStatsGetMessagePublicForwards_5F150144{}
}

type MethodStatsGetMessageStats_B6E0A3F5 struct {
	FFlags1   uint32
	FDark2    bool
	FChannel3 core.Value
	FMsgId4   int32
}

func (*MethodStatsGetMessageStats_B6E0A3F5) TLID() uint32   { return 0xb6e0a3f5 }
func (*MethodStatsGetMessageStats_B6E0A3F5) TLName() string { return "stats.getMessageStats" }
func NewMethodStatsGetMessageStats_B6E0A3F5() *MethodStatsGetMessageStats_B6E0A3F5 {
	return &MethodStatsGetMessageStats_B6E0A3F5{}
}

type MethodStatsGetPollStats_C27DFA68 struct {
	FFlags1 uint32
	FDark2  bool
	FPeer3  core.Value
	FMsgId4 int32
}

func (*MethodStatsGetPollStats_C27DFA68) TLID() uint32   { return 0xc27dfa68 }
func (*MethodStatsGetPollStats_C27DFA68) TLName() string { return "stats.getPollStats" }
func NewMethodStatsGetPollStats_C27DFA68() *MethodStatsGetPollStats_C27DFA68 {
	return &MethodStatsGetPollStats_C27DFA68{}
}

type MethodStatsGetStoryPublicForwards_A6437EF6 struct {
	FPeer1   core.Value
	FId2     int32
	FOffset3 core.String
	FLimit4  int32
}

func (*MethodStatsGetStoryPublicForwards_A6437EF6) TLID() uint32 { return 0xa6437ef6 }
func (*MethodStatsGetStoryPublicForwards_A6437EF6) TLName() string {
	return "stats.getStoryPublicForwards"
}
func NewMethodStatsGetStoryPublicForwards_A6437EF6() *MethodStatsGetStoryPublicForwards_A6437EF6 {
	return &MethodStatsGetStoryPublicForwards_A6437EF6{}
}

type MethodStatsGetStoryStats_374FEF40 struct {
	FFlags1 uint32
	FDark2  bool
	FPeer3  core.Value
	FId4    int32
}

func (*MethodStatsGetStoryStats_374FEF40) TLID() uint32   { return 0x374fef40 }
func (*MethodStatsGetStoryStats_374FEF40) TLName() string { return "stats.getStoryStats" }
func NewMethodStatsGetStoryStats_374FEF40() *MethodStatsGetStoryStats_374FEF40 {
	return &MethodStatsGetStoryStats_374FEF40{}
}

type MethodStatsLoadAsyncGraph_621D5FA0 struct {
	FFlags1 uint32
	FToken2 core.String
	FX3     *int64
}

func (*MethodStatsLoadAsyncGraph_621D5FA0) TLID() uint32   { return 0x621d5fa0 }
func (*MethodStatsLoadAsyncGraph_621D5FA0) TLName() string { return "stats.loadAsyncGraph" }
func NewMethodStatsLoadAsyncGraph_621D5FA0() *MethodStatsLoadAsyncGraph_621D5FA0 {
	return &MethodStatsLoadAsyncGraph_621D5FA0{}
}

type ConstructorStatsMegagroupStats_EF7FF916 struct {
	FPeriod1                  core.Value
	FMembers2                 core.Value
	FMessages3                core.Value
	FViewers4                 core.Value
	FPosters5                 core.Value
	FGrowthGraph6             core.Value
	FMembersGraph7            core.Value
	FNewMembersBySourceGraph8 core.Value
	FLanguagesGraph9          core.Value
	FMessagesGraph10          core.Value
	FActionsGraph11           core.Value
	FTopHoursGraph12          core.Value
	FWeekdaysGraph13          core.Value
	FTopPosters14             []core.Value
	FTopAdmins15              []core.Value
	FTopInviters16            []core.Value
	FUsers17                  []core.Value
}

func (*ConstructorStatsMegagroupStats_EF7FF916) TLID() uint32                { return 0xef7ff916 }
func (*ConstructorStatsMegagroupStats_EF7FF916) TLName() string              { return "stats.megagroupStats" }
func (*ConstructorStatsMegagroupStats_EF7FF916) isBoxedStatsMegagroupStats() {}
func NewConstructorStatsMegagroupStats_EF7FF916() *ConstructorStatsMegagroupStats_EF7FF916 {
	return &ConstructorStatsMegagroupStats_EF7FF916{}
}

type ConstructorStatsMessageStats_7FE91C14 struct {
	FViewsGraph1              core.Value
	FReactionsByEmotionGraph2 core.Value
}

func (*ConstructorStatsMessageStats_7FE91C14) TLID() uint32              { return 0x7fe91c14 }
func (*ConstructorStatsMessageStats_7FE91C14) TLName() string            { return "stats.messageStats" }
func (*ConstructorStatsMessageStats_7FE91C14) isBoxedStatsMessageStats() {}
func NewConstructorStatsMessageStats_7FE91C14() *ConstructorStatsMessageStats_7FE91C14 {
	return &ConstructorStatsMessageStats_7FE91C14{}
}

type ConstructorStatsPollStats_2999BEED struct {
	FVotesGraph1 core.Value
}

func (*ConstructorStatsPollStats_2999BEED) TLID() uint32           { return 0x2999beed }
func (*ConstructorStatsPollStats_2999BEED) TLName() string         { return "stats.pollStats" }
func (*ConstructorStatsPollStats_2999BEED) isBoxedStatsPollStats() {}
func NewConstructorStatsPollStats_2999BEED() *ConstructorStatsPollStats_2999BEED {
	return &ConstructorStatsPollStats_2999BEED{}
}

type ConstructorStatsPublicForwards_93037E20 struct {
	FFlags1      uint32
	FCount2      int32
	FForwards3   []core.Value
	FNextOffset4 *core.String
	FChats5      []core.Value
	FUsers6      []core.Value
}

func (*ConstructorStatsPublicForwards_93037E20) TLID() uint32                { return 0x93037e20 }
func (*ConstructorStatsPublicForwards_93037E20) TLName() string              { return "stats.publicForwards" }
func (*ConstructorStatsPublicForwards_93037E20) isBoxedStatsPublicForwards() {}
func NewConstructorStatsPublicForwards_93037E20() *ConstructorStatsPublicForwards_93037E20 {
	return &ConstructorStatsPublicForwards_93037E20{}
}

type ConstructorStatsStoryStats_50CD067C struct {
	FViewsGraph1              core.Value
	FReactionsByEmotionGraph2 core.Value
}

func (*ConstructorStatsStoryStats_50CD067C) TLID() uint32            { return 0x50cd067c }
func (*ConstructorStatsStoryStats_50CD067C) TLName() string          { return "stats.storyStats" }
func (*ConstructorStatsStoryStats_50CD067C) isBoxedStatsStoryStats() {}
func NewConstructorStatsStoryStats_50CD067C() *ConstructorStatsStoryStats_50CD067C {
	return &ConstructorStatsStoryStats_50CD067C{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "stats.broadcastStats", Constructor: 0x396ca5fc, Result: "stats.BroadcastStats", Function: false, Fields: []core.Field{{Name: "period", Type: "StatsDateRangeDays", Flag: -1, Index: 0}, {Name: "followers", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 1}, {Name: "views_per_post", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 2}, {Name: "shares_per_post", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 3}, {Name: "reactions_per_post", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 4}, {Name: "views_per_story", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 5}, {Name: "shares_per_story", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 6}, {Name: "reactions_per_story", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 7}, {Name: "enabled_notifications", Type: "StatsPercentValue", Flag: -1, Index: 8}, {Name: "growth_graph", Type: "StatsGraph", Flag: -1, Index: 9}, {Name: "followers_graph", Type: "StatsGraph", Flag: -1, Index: 10}, {Name: "mute_graph", Type: "StatsGraph", Flag: -1, Index: 11}, {Name: "top_hours_graph", Type: "StatsGraph", Flag: -1, Index: 12}, {Name: "interactions_graph", Type: "StatsGraph", Flag: -1, Index: 13}, {Name: "iv_interactions_graph", Type: "StatsGraph", Flag: -1, Index: 14}, {Name: "views_by_source_graph", Type: "StatsGraph", Flag: -1, Index: 15}, {Name: "new_followers_by_source_graph", Type: "StatsGraph", Flag: -1, Index: 16}, {Name: "languages_graph", Type: "StatsGraph", Flag: -1, Index: 17}, {Name: "reactions_by_emotion_graph", Type: "StatsGraph", Flag: -1, Index: 18}, {Name: "story_interactions_graph", Type: "StatsGraph", Flag: -1, Index: 19}, {Name: "story_reactions_by_emotion_graph", Type: "StatsGraph", Flag: -1, Index: 20}, {Name: "recent_posts_interactions", Type: "Vector<PostInteractionCounters>", Flag: -1, Index: 21}}}, func() core.Value { return &ConstructorStatsBroadcastStats_396CA5FC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.getBroadcastStats", Constructor: 0xab42441a, Result: "stats.BroadcastStats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}}}, func() core.Value { return &MethodStatsGetBroadcastStats_AB42441A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.getMegagroupStats", Constructor: 0xdcdf8607, Result: "stats.MegagroupStats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}}}, func() core.Value { return &MethodStatsGetMegagroupStats_DCDF8607{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.getMessagePublicForwards", Constructor: 0x5f150144, Result: "stats.PublicForwards", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "offset", Type: "string", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodStatsGetMessagePublicForwards_5F150144{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.getMessageStats", Constructor: 0xb6e0a3f5, Result: "stats.MessageStats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "msg_id", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodStatsGetMessageStats_B6E0A3F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.getPollStats", Constructor: 0xc27dfa68, Result: "stats.PollStats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "msg_id", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodStatsGetPollStats_C27DFA68{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.getStoryPublicForwards", Constructor: 0xa6437ef6, Result: "stats.PublicForwards", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "offset", Type: "string", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodStatsGetStoryPublicForwards_A6437EF6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.getStoryStats", Constructor: 0x374fef40, Result: "stats.StoryStats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "id", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodStatsGetStoryStats_374FEF40{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.loadAsyncGraph", Constructor: 0x621d5fa0, Result: "StatsGraph", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "token", Type: "string", Flag: -1, Index: 1}, {Name: "x", Type: "flags.0?long", Flag: 0, Index: 2}}}, func() core.Value { return &MethodStatsLoadAsyncGraph_621D5FA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.megagroupStats", Constructor: 0xef7ff916, Result: "stats.MegagroupStats", Function: false, Fields: []core.Field{{Name: "period", Type: "StatsDateRangeDays", Flag: -1, Index: 0}, {Name: "members", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 1}, {Name: "messages", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 2}, {Name: "viewers", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 3}, {Name: "posters", Type: "StatsAbsValueAndPrev", Flag: -1, Index: 4}, {Name: "growth_graph", Type: "StatsGraph", Flag: -1, Index: 5}, {Name: "members_graph", Type: "StatsGraph", Flag: -1, Index: 6}, {Name: "new_members_by_source_graph", Type: "StatsGraph", Flag: -1, Index: 7}, {Name: "languages_graph", Type: "StatsGraph", Flag: -1, Index: 8}, {Name: "messages_graph", Type: "StatsGraph", Flag: -1, Index: 9}, {Name: "actions_graph", Type: "StatsGraph", Flag: -1, Index: 10}, {Name: "top_hours_graph", Type: "StatsGraph", Flag: -1, Index: 11}, {Name: "weekdays_graph", Type: "StatsGraph", Flag: -1, Index: 12}, {Name: "top_posters", Type: "Vector<StatsGroupTopPoster>", Flag: -1, Index: 13}, {Name: "top_admins", Type: "Vector<StatsGroupTopAdmin>", Flag: -1, Index: 14}, {Name: "top_inviters", Type: "Vector<StatsGroupTopInviter>", Flag: -1, Index: 15}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 16}}}, func() core.Value { return &ConstructorStatsMegagroupStats_EF7FF916{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.messageStats", Constructor: 0x7fe91c14, Result: "stats.MessageStats", Function: false, Fields: []core.Field{{Name: "views_graph", Type: "StatsGraph", Flag: -1, Index: 0}, {Name: "reactions_by_emotion_graph", Type: "StatsGraph", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStatsMessageStats_7FE91C14{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.pollStats", Constructor: 0x2999beed, Result: "stats.PollStats", Function: false, Fields: []core.Field{{Name: "votes_graph", Type: "StatsGraph", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStatsPollStats_2999BEED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.publicForwards", Constructor: 0x93037e20, Result: "stats.PublicForwards", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "forwards", Type: "Vector<PublicForward>", Flag: -1, Index: 2}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorStatsPublicForwards_93037E20{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stats.storyStats", Constructor: 0x50cd067c, Result: "stats.StoryStats", Function: false, Fields: []core.Field{{Name: "views_graph", Type: "StatsGraph", Flag: -1, Index: 0}, {Name: "reactions_by_emotion_graph", Type: "StatsGraph", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStatsStoryStats_50CD067C{} }); err != nil {
		return err
	}
	return nil
}
