package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/audinue/gateway/namedargs"
)

func main() {
	hosts, err := namedargs.Parse(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	proxies := make(map[string]*httputil.ReverseProxy, len(hosts))
	for source, target := range hosts {
		targetURL, err := url.Parse(fmt.Sprintf("http://%s", target))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s -> %s\n", source, targetURL)
		proxies[source] = httputil.NewSingleHostReverseProxy(targetURL)
	}
	http.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		proxy, ok := proxies[host]
		if !ok {
			rw.WriteHeader(http.StatusNotFound)
			return
		}
		proxy.ServeHTTP(rw, r)
	})
	http.ListenAndServe(":80", nil)
}
