package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"net/http"
	"os"
	"strconv"
	"time"
	"workshop/adapters"
	"workshop/application"
)

//go:embed content/labs.json
var source []byte

//go:embed index.html
var page []byte

//go:embed docs/openapi.json
var spec []byte

func load(data []byte) (application.Course, error) {
	c := application.Course{Parser: adapters.YAML{}}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&c.Labs); err != nil {
		return c, err
	}
	if len(c.Labs) == 0 {
		return c, fmt.Errorf("trilha vazia")
	}
	return c, nil
}
func serve(course application.Course) error {
	r := http.NewServeMux()
	r.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		w.Write(page)
	})
	r.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<!doctype html><title>Swagger UI</title><link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css"><div id="swagger"></div><script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script><script>SwaggerUIBundle({url:'/openapi.json',dom_id:'#swagger'})</script>`)
	})
	r.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(spec)
	})
	r.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})
	r.HandleFunc("GET /labs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(course.Catalog())
	})
	r.HandleFunc("POST /labs/{index}/check", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body struct{ Source string }
		index, err := strconv.Atoi(r.PathValue("index"))
		if err != nil || json.NewDecoder(http.MaxBytesReader(w, r.Body, 50000)).Decode(&body) != nil {
			w.WriteHeader(422)
			fmt.Fprint(w, `{"detail":"Entrada inválida"}`)
			return
		}
		result, err := course.Check(index, body.Source)
		if err != nil {
			status := 422
			if err == application.Missing {
				status = 404
			}
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(result)
	})
	server := http.Server{Addr: "127.0.0.1:8000", Handler: r, ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}
func main() {
	var course application.Course
	var namespace string
	cmd := &cobra.Command{Use: "oficina", SilenceUsage: true, PersistentPreRunE: func(c *cobra.Command, _ []string) error {
		data := source
		var err error
		if namespace != "" {
			data, err = adapters.FromCluster(c.Context(), namespace)
			if err != nil {
				return err
			}
		}
		course, err = load(data)
		return err
	}}
	cmd.PersistentFlags().StringVar(&namespace, "namespace", "", "Ler o ConfigMap oficina do namespace no contexto atual")
	cmd.AddCommand(&cobra.Command{Use: "serve", Short: "Abrir o servidor local", RunE: func(*cobra.Command, []string) error { return serve(course) }})
	cmd.AddCommand(&cobra.Command{Use: "list", Short: "Listar os laboratórios", Run: func(*cobra.Command, []string) {
		for i, l := range course.Catalog() {
			fmt.Println(i, l.Title)
		}
	}})
	cmd.AddCommand(&cobra.Command{Use: "check INDICE ARQUIVO", Short: "Avaliar um manifesto YAML", Args: cobra.ExactArgs(2), RunE: func(c *cobra.Command, args []string) error {
		i, e := strconv.Atoi(args[0])
		if e != nil {
			return e
		}
		data, e := os.ReadFile(args[1])
		if e != nil {
			return e
		}
		result, e := course.Check(i, string(data))
		if e != nil {
			return e
		}
		json.NewEncoder(os.Stdout).Encode(result)
		if !result.Passed {
			return fmt.Errorf("verificações pendentes")
		}
		return nil
	}})
	if cmd.Execute() != nil {
		os.Exit(1)
	}
}
