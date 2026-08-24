package closer

import (
	"fmt"
	"strings"
	"sync"
)

// Closer — интерфейс для объектов, которые нужно закрыть
type Closer interface {
	Close() error
}

type Manager struct {
	mu    sync.Mutex
	funcs []func() error
}

func New() *Manager {
	return &Manager{}
}

// Add добавляет объект, реализующий интерфейс Close
func (c *Manager) Add(obj Closer) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.funcs = append(c.funcs, obj.Close)
}

// AddFunc добавляет произвольную функцию закрытия
func (c *Manager) AddFunc(f func() error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.funcs = append(c.funcs, f)
}

// Close выполняет закрытие всех ресурсов в обратном порядке (LIFO)
func (c *Manager) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var errs []string
	// Идем в обратном порядке: последний открыт — первый закрыт
	for i := len(c.funcs) - 1; i >= 0; i-- {
		if err := c.funcs[i](); err != nil {
			errs = append(errs, err.Error())
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("closer failures: %s", strings.Join(errs, "; "))
	}
	return nil
}
