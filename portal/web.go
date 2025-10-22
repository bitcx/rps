package portal

import (
	"bytes"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
)

type Dashboard struct {
	collector *Collector
	addr      string
	templates *template.Template
}

func NewDashboard(collector *Collector, addr string) *Dashboard {
	// 解析模板，禁用自动转义
	tmpl := template.New("").Funcs(template.FuncMap{
		"safeJS": func(s string) template.JS {
			return template.JS(s)
		},
		"safeHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
	})

	tmpl, err := tmpl.Parse(dashboardHTML)
	if err != nil {
		log.Fatalf("Failed to parse template: %v", err)
	}

	return &Dashboard{
		collector: collector,
		addr:      addr,
		templates: tmpl,
	}
}

func (d *Dashboard) Start() error {
	http.HandleFunc("/", d.handleDashboard)
	http.HandleFunc("/api/metrics", d.handleMetricsAPI)
	http.HandleFunc("/api/channels", d.handleChannelsAPI)
	http.HandleFunc("/api/consumers", d.handleConsumersAPI)
	http.HandleFunc("/api/system", d.handleSystemAPI)

	log.Printf("Dashboard server starting on %s", d.addr)
	return http.ListenAndServe(d.addr, nil)
}

func (d *Dashboard) handleDashboard(w http.ResponseWriter, r *http.Request) {
	// 使用转义后的模板
	var buf bytes.Buffer
	if err := d.templates.Execute(&buf, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func (d *Dashboard) handleMetricsAPI(w http.ResponseWriter, r *http.Request) {
	metrics := d.collector.GetMetrics()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (d *Dashboard) handleChannelsAPI(w http.ResponseWriter, r *http.Request) {
	metrics := d.collector.GetMetrics()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics.Channels); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (d *Dashboard) handleConsumersAPI(w http.ResponseWriter, r *http.Request) {
	metrics := d.collector.GetMetrics()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics.Consumers); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (d *Dashboard) handleSystemAPI(w http.ResponseWriter, r *http.Request) {
	metrics := d.collector.GetMetrics()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics.System); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
