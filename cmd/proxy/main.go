package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
	"time"
)

type LoadBalancer struct {
	counter atomic.Uint64
	servers []*httputil.ReverseProxy
}

func NewLoadBalancer(backendURLs []string) *LoadBalancer {
	 if len(backendURLs) == 0 {
        log.Fatal("No backend servers configured")
    }
	lb := &LoadBalancer{}

	for _, backendUrl := range backendURLs { // index and url
		target, err := url.Parse(backendUrl)
		if err != nil {
			log.Fatal(err)
		}
		//create reverse proxy
		proxy := httputil.NewSingleHostReverseProxy(target)
		//handle proxy error
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("Backend error %v", err)
			http.Error(w, "Backend server unavailable", http.StatusBadGateway)

		}
		lb.servers = append(lb.servers, proxy)
	}
	return lb
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	index := (lb.counter.Add(1) - 1) % uint64(len(lb.servers))
	log.Printf("Forwarding requesting to backend url %d", index+1)
	lb.servers[index].ServeHTTP(w, r)
}

func main() {
	backendURLs := []string{
		"http://localhost:3000",
		"http://localhost:3001",
		"http://localhost:3002",
	}
	lb:=NewLoadBalancer(backendURLs)
	server:=&http.Server{
		Addr: ":8080",
		Handler: lb,
		ReadTimeout: 5*time.Second,

	}
	log.Println("Load balancer running on :8080")
	if err:=server.ListenAndServe();
	err!=nil && err!=http.ErrServerClosed{
		log.Fatal(err)
	}
}
