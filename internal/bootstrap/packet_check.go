package bootstrap

// SetPacketCheck is an internal component-verification hook. It runs on outgoing
// encrypted packets immediately before transport framing. A checker must not
// mutate/retain packets or call session methods: sync exchanges hold the state
// lock. Checks are off by default and do not capture keys or payloads themselves.
func (x *EncryptedSession) SetPacketCheck(check func([]byte) error) bool {
	if x == nil {
		return false
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.connection == nil {
		return false
	}
	if check == nil {
		x.connection.packetCheck.Store(nil)
	} else {
		value := packetCheck(check)
		x.connection.packetCheck.Store(&value)
	}
	return true
}
