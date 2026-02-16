package health

import (
	"net"
	"net/url"
	"sync"
	"time"
)

var (
	defaultHealthCheckTimeout = 10 * time.Second
	defaultHealthCheckPeriod  = 10 * time.Second
	defaultHealthCheck        = func(addr *url.URL) bool {
		conn, err := net.DialTimeout("tcp", addr.Host, defaultHealthCheckTimeout)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}
)

// ProxyHealth проверяет доступность источника
// прокси-сервера
type ProxyHealth struct {
	origin *url.URL

	mu          sync.Mutex
	check       func(addr *url.URL) bool
	period      time.Duration
	cancel      chan struct{}
	isAvailable bool
}

func NewProxyHealth(origin *url.URL) *ProxyHealth {
	h := &ProxyHealth{
		origin:      origin,
		check:       defaultHealthCheck,
		period:      defaultHealthCheckPeriod,
		cancel:      make(chan struct{}),
		isAvailable: defaultHealthCheck(origin),
	}
	h.run()

	return h
}

func (h *ProxyHealth) IsAvailable() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.isAvailable
}

// SetHealthCheck устанавливает функцию проверки, как
// алгоритм проверки доступности сервиса и вызывает ее
// с заданным интервалом, предоставляет конкурентный
// способ настройки алгоритма проверки
// работоспособности, поэтому функция Stop не должна
// вызываться перед SetHealthCheck
func (h *ProxyHealth) SetHealthCheck(check func(addr *url.URL) bool, period time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.stop()
	h.check = check
	h.period = period
	h.cancel = make(chan struct{})
	h.isAvailable = h.check(h.origin)
	h.run()
}

// Stop корректно заканчивает выполнение экземпляра,
// используется, когда экземпляр больше не нужен
func (h *ProxyHealth) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stop()
}

// run запускает функцию проверки в новой горутине
func (h *ProxyHealth) run() {
	checkHealth := func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		isAvailable := h.check(h.origin)
		h.isAvailable = isAvailable
	}

	go func() {
		t := time.NewTicker(h.period)
		for {
			select {
			case <-t.C:
				checkHealth()
			case <-h.cancel:
				t.Stop()
				return
			}
		}
	}()
}

// stop останавливает запущенную функцию проверки
func (h *ProxyHealth) stop() {
	if h.cancel != nil {
		h.cancel <- struct{}{}
		close(h.cancel)
		h.cancel = nil
	}
}
