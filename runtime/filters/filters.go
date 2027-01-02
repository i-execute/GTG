package filters

import "github.com/i-execute/GTG/runtime"

func kind(value runtime.MessageKind) runtime.Filter {
	return func(update runtime.Update) bool {
		message := update.PrimaryMessage()
		return message != nil && message.Kind == value
	}
}

func Text() runtime.Filter  { return kind(runtime.KindText) }
func Photo() runtime.Filter { return kind(runtime.KindPhoto) }
func Video() runtime.Filter { return kind(runtime.KindVideo) }
func Animation() runtime.Filter {
	return kind(runtime.KindAnimation)
}
func Sticker() runtime.Filter { return kind(runtime.KindSticker) }
func Voice() runtime.Filter   { return kind(runtime.KindVoice) }
func VideoNote() runtime.Filter {
	return kind(runtime.KindVideoNote)
}
func Audio() runtime.Filter    { return kind(runtime.KindAudio) }
func Document() runtime.Filter { return kind(runtime.KindDocument) }
func Location() runtime.Filter { return kind(runtime.KindLocation) }
func Venue() runtime.Filter    { return kind(runtime.KindVenue) }
func Contact() runtime.Filter  { return kind(runtime.KindContact) }
func Poll() runtime.Filter     { return kind(runtime.KindPoll) }
func Dice() runtime.Filter     { return kind(runtime.KindDice) }
func Game() runtime.Filter     { return kind(runtime.KindGame) }
func Story() runtime.Filter    { return kind(runtime.KindStory) }
func WebPage() runtime.Filter  { return kind(runtime.KindWebPage) }
func Service() runtime.Filter  { return kind(runtime.KindService) }

func Media() runtime.Filter {
	return func(update runtime.Update) bool {
		message := update.PrimaryMessage()
		return message != nil && message.IsMedia()
	}
}

func Forwarded() runtime.Filter {
	return func(update runtime.Update) bool {
		message := update.PrimaryMessage()
		return message != nil && message.Forward != nil
	}
}

func Reply() runtime.Filter {
	return func(update runtime.Update) bool {
		message := update.PrimaryMessage()
		return message != nil && message.Reply != nil
	}
}
