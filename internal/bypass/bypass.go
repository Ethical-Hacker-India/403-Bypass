package bypass

import (
	"fmt"
	"net/http"
	"time"
)

type Result struct {
	URL       string
	Status    int
	Technique string
}

func Run(target string) ([]Result, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	techniques := []struct {
		name  string
		apply func(*http.Request, string)
	}{
		{"path-case", func(r *http.Request, u string) {}},
		{"trailing-slash", func(r *http.Request, u string) {}},
		{"double-slash", func(r *http.Request, u string) {}},
		{"dot-suffix", func(r *http.Request, u string) {}},
		{"header-xff", func(r *http.Request, u string) {
			r.Header.Set("X-Forwarded-For", "127.0.0.1")
			r.Header.Set("X-Real-IP", "127.0.0.1")
		}},
		{"method-override", func(r *http.Request, u string) {
			r.Header.Set("X-HTTP-Method-Override", "GET")
		}},
	}

	var out []Result
	for _, t := range techniques {
		req, err := http.NewRequest(http.MethodGet, target, nil)
		if err != nil {
			continue
		}
		t.apply(req, target)
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()
		out = append(out, Result{
			URL:       fmt.Sprintf("%s [%s]", target, t.name),
			Status:    resp.StatusCode,
			Technique: t.name,
		})
	}
	return out, nil
}