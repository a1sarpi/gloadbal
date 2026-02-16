package loadbalancer

import (
	"net/http"

	"github.com/a1sarpi/gloadbal/iterator"
)

// LoadBalancer обертка над итератором, чтобы
// обрабатывать прием HTTP-запросов
type LoadBalancer struct {
	iter iterator.Iterator
}

// NewLoadBalancer возвращает балансер с выбранным
// типом итератора
func NewLoadBalancer(iterator iterator.Iterator) *LoadBalancer {
	return &LoadBalancer{iter: iterator}
}

// ServeHTTP обрабатывает запрос с помощью следующего
// прокси сервера из итератора
func (l *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, err := l.iter.Next()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("The server didn't respong=d"))
		return
	}
	p.ServeHTTP(w, r)
}
