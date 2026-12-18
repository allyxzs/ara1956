package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const porta = 19560

func healthJSON() string {
	return `{"ok":true,"agente":"ara1956","porta":19560}`
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, healthJSON())
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		out, err := demoJSON()
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(500)
			fmt.Fprintf(w, `{"error":%q}`, err.Error())
			return
		}
		io.WriteString(w, out)
	})
	mux.HandleFunc("/api/temperatures", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			io.WriteString(w, `{"error":"POST only"}`)
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		var probe json.RawMessage
		if json.Unmarshal(body, &probe) != nil {
			w.WriteHeader(400)
			io.WriteString(w, `{"error":"invalid JSON"}`)
			return
		}
		out, err := runJSON(body)
		if err != nil {
			w.WriteHeader(400)
			fmt.Fprintf(w, `{"error":%q}`, err.Error())
			return
		}
		io.WriteString(w, out)
	})
	return mux
}

func serve() error {
	fmt.Printf("ara1956 at http://127.0.0.1:%d\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
}
