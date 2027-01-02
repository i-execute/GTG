package entities

func MarkedID(kind Kind, raw int64) (int64, bool) {
	if !validRawID(kind, raw) {
		return 0, false
	}
	switch kind {
	case User:
		return raw, true
	case Chat:
		return -raw, true
	case Channel:
		return -channelMark - raw, true
	}
	return 0, false
}
