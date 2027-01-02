package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
)

func main() {
	router := chi.NewRouter()
	router.Use(middleware.Logger)

	config := huma.DefaultConfig("ID", "developer")
	config.DocsPath = ""

	api := humachi.New(router, config)

	router.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html>
<html>
<head>
    <title>Документация</title>
    <meta name="viewport" content="width=device-width, initial-scale=1">
</head>
<body>
    <div id="app"></div>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
    <script>
        Scalar.createApiReference('#app', {
            url: '/openapi.json',
            theme: 'default'
        })
    </script>
</body>
</html>`))
	})

	_ = api

	log.Fatal(http.ListenAndServe(":8000", router))
}
