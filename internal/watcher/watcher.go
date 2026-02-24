package watcher

import (
	"log"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

type OnChangeFunc func(path string)

type Watcher struct {
	fsw      *fsnotify.Watcher
	files    map[string]struct{} // absolute paths of watched files
	onChange OnChangeFunc
	debounce time.Duration
}

func New(paths []string, onChange OnChangeFunc) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		fsw:      fsw,
		files:    make(map[string]struct{}),
		onChange: onChange,
		debounce: 2 * time.Second,
	}

	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			fsw.Close()
			return nil, err
		}
		w.files[abs] = struct{}{}

		// Watch the directory containing the file (fsnotify watches dirs)
		dir := filepath.Dir(abs)
		if err := fsw.Add(dir); err != nil {
			fsw.Close()
			return nil, err
		}
	}

	return w, nil
}

func (w *Watcher) Run() {
	timers := make(map[string]*time.Timer)

	for {
		select {
		case event, ok := <-w.fsw.Events:
			if !ok {
				return
			}
			if !event.Has(fsnotify.Write) && !event.Has(fsnotify.Create) {
				continue
			}

			abs, err := filepath.Abs(event.Name)
			if err != nil {
				continue
			}

			if _, watched := w.files[abs]; !watched {
				continue
			}

			// Debounce: reset timer for this file
			if t, exists := timers[abs]; exists {
				t.Stop()
			}
			path := abs
			timers[abs] = time.AfterFunc(w.debounce, func() {
				log.Printf("file changed: %s", path)
				w.onChange(path)
			})

		case err, ok := <-w.fsw.Errors:
			if !ok {
				return
			}
			log.Printf("watcher error: %v", err)
		}
	}
}

func (w *Watcher) Close() error {
	return w.fsw.Close()
}
