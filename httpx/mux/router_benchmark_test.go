package mux

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkRouterMiddleware(b *testing.B) {
	const path = "/benchmark"
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	b.Run("None", func(b *testing.B) {
		router := New()
		router.GET(path, handler)
		benchmarkRouterRequests(b, router, path)
	})

	for _, depth := range []int{1, 4} {
		b.Run(fmt.Sprintf("Depth=%d", depth), func(b *testing.B) {
			native := make([]Middleware, depth)
			functions := make([]MiddlewareFunc, depth)
			individual := make([]Middleware, depth)
			for i := range depth {
				native[i] = func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						next.ServeHTTP(w, r)
					})
				}
				functions[i] = func(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
					next(w, r)
				}
				individual[i] = AdaptMiddlewareFunc(functions[i])
			}
			batch := []Middleware{AdaptMiddlewareFunc(functions...)}

			cases := []struct {
				name                 string
				global, group, route []Middleware
			}{
				{name: "GlobalNative", global: native},
				{name: "GlobalBatch", global: batch},
				{name: "GlobalIndividual", global: individual},
				{name: "GroupBatch", group: batch},
				{name: "RouteBatch", route: batch},
			}
			for _, benchmark := range cases {
				b.Run(benchmark.name, func(b *testing.B) {
					router := New()
					router.Use(benchmark.global...)
					if benchmark.group != nil {
						router.Group("", benchmark.group...).GET(path, handler)
					} else {
						router.GET(path, handler, benchmark.route...)
					}
					benchmarkRouterRequests(b, router, path)
				})
			}
		})
	}
}

func benchmarkRouterRequests(b *testing.B, router *Router, path string) {
	b.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	writer := &benchmarkResponseWriter{header: make(http.Header)}
	router.ServeHTTP(writer, request)
	if writer.status != http.StatusNoContent {
		b.Fatalf("status = %d, want %d", writer.status, http.StatusNoContent)
	}

	b.ReportAllocs()
	for b.Loop() {
		router.ServeHTTP(writer, request)
	}
}

type benchmarkResponseWriter struct {
	header http.Header
	status int
}

func (w *benchmarkResponseWriter) Header() http.Header { return w.header }

func (w *benchmarkResponseWriter) Write(p []byte) (int, error) { return len(p), nil }

func (w *benchmarkResponseWriter) WriteHeader(status int) { w.status = status }
