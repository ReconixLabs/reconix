package templates

import "io/fs"

// Loader is responsible for loading template definitions from the filesystem.
type Loader struct {
	FS fs.FS
}

// LoadAll loads all templates from the underlying filesystem.
func (l *Loader) LoadAll() error {
	// TODO: implement template discovery and loading
	return nil
}
