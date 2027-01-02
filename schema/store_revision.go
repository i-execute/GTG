package schema

// WithTDLibRevision returns an independent TDLib tracker for the same cache,
// HTTP client and response limit. Desktop mirrors and resolvers do not carry over.
func (s *DesktopStore) WithTDLibRevision(revision string) (*DesktopStore, error) {
	if s == nil {
		return nil, ErrDesktop
	}
	return NewTDLib(TDLibOptions{Dir: s.dir, Revision: revision, Client: s.client, MaxBytes: s.maxBytes})
}
