package plugin

import (
	"log"
	"os"
	"path/filepath"
)

// writePrivate writes b to path whole, readable by the user alone: plugins
// keep tokens and cookies there. The folder is made private too, also when
// an older version made it readable by all.
func writePrivate(path string, b []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o700)
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp, 0o600)
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

// setAside keeps a damaged file as NAME.bad, which would be lost as it is
// written again.
func setAside(path string) {
	if err := os.Rename(path, path+".bad"); err == nil {
		log.Printf("plugins: %s is damaged; kept as %s.bad", path, filepath.Base(path))
	}
}
