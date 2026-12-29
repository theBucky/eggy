package apps

import (
	"sync"

	"github.com/theBucky/eggy/internal/apps/install"
)

type waitlist struct {
	mu       sync.Mutex
	upgrades map[string]pending
}

type pending struct {
	staged *install.Staged
	answer chan bool
}

func (w *waitlist) add(path string, staged *install.Staged) <-chan bool {
	answer := make(chan bool, 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.upgrades == nil {
		w.upgrades = map[string]pending{}
	}

	w.upgrades[path] = pending{staged: staged, answer: answer}

	return answer
}

// settle ends a wait under the lock, so that discard returns only once a discarded release is gone.
func (w *waitlist) settle(path string, end func(pending)) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if upgrade, ok := w.upgrades[path]; ok {
		end(upgrade)
		delete(w.upgrades, path)
	}
}

func (w *waitlist) discard() {
	w.mu.Lock()
	defer w.mu.Unlock()

	for _, upgrade := range w.upgrades {
		upgrade.staged.Discard()
	}
}
