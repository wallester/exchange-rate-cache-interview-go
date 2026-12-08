package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"time"

	"interview/exchange-rate-cache/internal/controller"
	"interview/exchange-rate-cache/internal/integration/fixture"
	"interview/exchange-rate-cache/internal/service"
)

func main() {
	serve := flag.Bool("serve", false, "start a real HTTP server")
	addr := flag.String("addr", ":8080", "HTTP listen address")

	flag.Parse()

	rates := service.NewService(fixture.Provider{}, service.SystemClock{}, time.Minute)

	handler := controller.NewHandler(rates)
	if *serve {
		server := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}

		log.Printf("Interview API listening on %s", *addr)
		log.Fatal(server.ListenAndServe())
	}

	for _, path := range []string{"/health", "/rate?from=EUR&to=USD"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		fmt.Printf("%s -> HTTP %d %s", path, w.Code, w.Body.String())
	}
}
