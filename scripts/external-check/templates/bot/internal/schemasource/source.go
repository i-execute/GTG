package schemasource

import "github.com/i-execute/GTG/schema"

func Open(dir string) (*schema.DesktopStore, error) {
	return open(schema.DesktopOptions{Dir: dir})
}
func open(opts schema.DesktopOptions) (*schema.DesktopStore, error) {
	store, err := schema.NewDesktop(opts)
	if err != nil {
		return nil, err
	}
	if tracker, ok := any(store).(interface {
		WithTDLibRevision(string) (*schema.DesktopStore, error)
	}); ok {
		return tracker.WithTDLibRevision("latest")
	}
	return store, nil
}
