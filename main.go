// main.go
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"time"

	"github.com/a1sarpi/gloadbal/iterator"
	"github.com/a1sarpi/gloadbal/loadbalancer"
	"github.com/a1sarpi/gloadbal/proxy"
)

func main() {
	algo := flag.String("algo", "rr", "balancing algorithm: rr | wrr | lc | rnd")
	lbAddr := flag.String("listen", ":8080", "load balancer listen address")
	flag.Parse()

	// 1) Поднимаем тестовые backend'ы
	backends := []string{":9001", ":9002", ":9003"}
	for i, addr := range backends {
		i := i
		addr := addr
		go func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				// Даем чуть разную задержку, чтобы было заметнее в least-connections
				time.Sleep(time.Duration(30+20*i) * time.Millisecond)
				fmt.Fprintf(w, "backend=%s path=%s\n", addr, r.URL.Path)
			})
			log.Printf("backend %s started", addr)
			log.Fatal(http.ListenAndServe(addr, mux))
		}()
	}

	time.Sleep(200 * time.Millisecond) // чтобы backend'ы успели подняться

	// 2) Создаем proxy объекты на backend'ы
	p1 := mustProxy("http://127.0.0.1:9001")
	p2 := mustProxy("http://127.0.0.1:9002")
	p3 := mustProxy("http://127.0.0.1:9003")

	// 3) Выбираем итератор (алгоритм)
	var it iterator.Iterator
	switch *algo {
	case "rr":
		it = iterator.NewRoundRobin(p1, p2, p3) // Round Robin
	case "lc":
		it = iterator.NewLeastConnections(p1, p2, p3) // Least Connections
	case "rnd":
		it = iterator.NewRandom(func() { rand.Seed(time.Now().UnixNano()) }, p1, p2, p3) // Random [file:3]
	case "wrr":
		it = iterator.NewWeightedRoundRobin(map[*proxy.Proxy]int32{
			p1: 5,
			p2: 2,
			p3: 1,
		}) // Weighted Round Robin
	default:
		log.Fatalf("unknown -algo=%s (use rr|wrr|lc|rnd)", *algo)
	}

	// 4) Запускаем балансировщик
	lb := loadbalancer.NewLoadBalancer(it) // http.Handler
	log.Printf("load balancer started on %s (algo=%s)", *lbAddr, *algo)
	log.Fatal(http.ListenAndServe(*lbAddr, lb))
}

func mustProxy(raw string) *proxy.Proxy {
	u, err := url.Parse(raw)
	if err != nil {
		log.Fatal(err)
	}
	return proxy.NewProxy(u) // ReverseProxy wrapper
}
