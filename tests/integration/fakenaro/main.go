// Command fakenaro is a loopback-only fake Narou provider for the
// multi-process integration qualification (task 0101). It serves the two
// HTTP surfaces the real pipeline touches: the NCDE novel API metadata
// endpoint consumed by Release Watcher (RELEASE_WATCHER_NARO_API_BASE) and
// the catalog/episode pages consumed by the protocol-compatible downloader
// candidate. It never contacts the real network and never writes outside its
// state file.
//
// The chapter inventory is read from a JSON state file on every request
// ({"count": N, "title": "..."}), so the qualification script can grow the
// inventory between Release Watcher operations without restarting anything.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

type fakeState struct {
	Count int    `json:"count"`
	Title string `json:"title"`
}

func main() {
	addr := flag.String("addr", "127.0.0.1:0", "listen address; port 0 selects an ephemeral port")
	statePath := flag.String("state", "", "JSON state file with the current chapter count (required)")
	ncode := flag.String("ncode", "N2166FE", "canonical work identity served by this fake")
	flag.Parse()
	if strings.TrimSpace(*statePath) == "" {
		log.Fatalf("fakenaro: --state is required")
	}
	identity := strings.ToUpper(strings.TrimSpace(*ncode))
	if identity == "" {
		log.Fatalf("fakenaro: --ncode is required")
	}

	mux := http.NewServeMux()
	srv := &server{statePath: *statePath, ncode: identity}
	mux.HandleFunc("/novelapi/api", srv.handleAPI)
	mux.HandleFunc("/novelapi/api/", srv.handleAPI)
	mux.HandleFunc("/", srv.handleRoot)

	httpServer := &http.Server{Handler: logRequests(mux)}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("fakenaro: listen %s: %v", *addr, err)
	}
	// The qualification script reads this line to learn the bound address.
	// *os.File writes are unbuffered, so the line is visible immediately.
	fmt.Fprintf(os.Stdout, "LISTENING %s\n", ln.Addr().String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() { errCh <- httpServer.Serve(ln) }()
	select {
	case <-ctx.Done():
		_ = httpServer.Close()
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("fakenaro: serve: %v", err)
		}
	}
}

type server struct {
	statePath string
	ncode     string
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("fakenaro: %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func (s *server) loadState() (fakeState, error) {
	raw, err := os.ReadFile(s.statePath)
	if err != nil {
		return fakeState{}, err
	}
	var st fakeState
	if err := json.Unmarshal(raw, &st); err != nil {
		return fakeState{}, err
	}
	if st.Count < 1 {
		return fakeState{}, fmt.Errorf("state count must be at least 1")
	}
	if strings.TrimSpace(st.Title) == "" {
		st.Title = "Квалификационное произведение"
	}
	return st, nil
}

// handleAPI serves the NCDE metadata endpoint. The real API answers with a
// two-element array: a header carrying allcount and the novel metadata.
func (s *server) handleAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	st, err := s.loadState()
	if err != nil {
		http.Error(w, "fake state unreadable: "+err.Error(), http.StatusInternalServerError)
		return
	}
	body, err := json.Marshal([]any{
		map[string]any{"allcount": st.Count},
		map[string]any{
			"title":          st.Title,
			"ncode":          s.ncode,
			"writer":         "qualification-fake",
			"general_all_no": st.Count,
			"general_lastup": "2026-12-01 12:00",
			"novel_type":     1,
			"end":            0,
		},
	})
	if err != nil {
		http.Error(w, "marshal: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

// handleRoot serves the catalog listing (/<NCODE>/) and episode pages
// (/<NCODE>/<number>/). Pages beyond the first are deliberately empty so the
// watcher's catalog pagination reaches a clean exhaustion.
func (s *server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	segments := splitPath(r.URL.Path)
	if len(segments) == 0 || !strings.EqualFold(segments[0], s.ncode) {
		http.NotFound(w, r)
		return
	}
	st, err := s.loadState()
	if err != nil {
		http.Error(w, "fake state unreadable: "+err.Error(), http.StatusInternalServerError)
		return
	}
	switch len(segments) {
	case 1:
		s.serveCatalog(w, r, st)
	case 2:
		number, err := strconv.Atoi(segments[1])
		if err != nil || number < 1 || number > st.Count {
			http.NotFound(w, r)
			return
		}
		s.serveEpisode(w, st, number)
	default:
		http.NotFound(w, r)
	}
}

func splitPath(p string) []string {
	var out []string
	for _, seg := range strings.Split(strings.Trim(p, "/"), "/") {
		if seg != "" {
			out = append(out, seg)
		}
	}
	return out
}

func (s *server) serveCatalog(w http.ResponseWriter, r *http.Request, st fakeState) {
	page := 1
	if raw := r.URL.Query().Get("p"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			http.Error(w, "invalid page", http.StatusBadRequest)
			return
		}
		page = parsed
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if page > 1 {
		// An empty chapter list on a later page is the watcher's clean
		// exhaustion signal.
		_, _ = fmt.Fprint(w, "<html><body><div class=\"p-list-body\"></div></body></html>")
		return
	}
	var b strings.Builder
	b.WriteString("<html><body><div class=\"p-eplist-body\">")
	// Newest first, mirroring the real catalog ordering.
	for number := st.Count; number >= 1; number-- {
		fmt.Fprintf(&b,
			"<div class=\"p-eplist-list-div1\"><a class=\"p-eplist__subtitle\" href=\"/%s/%d/\">第%d話 %s</a>"+
				"<div class=\"p-eplist__update\">2026-12-01 12:00<span title=\"2026-12-01 12:00\"></span></div></div>",
			strings.ToLower(s.ncode), number, number, st.Title)
	}
	b.WriteString("</div></body></html>")
	_, _ = fmt.Fprint(w, b.String())
}

func (s *server) serveEpisode(w http.ResponseWriter, st fakeState, number int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var b strings.Builder
	fmt.Fprintf(&b, "<html><body><h1 class=\"p-novel__title\">第%d話 %s</h1>", number, st.Title)
	b.WriteString("<div class=\"p-novel__body\"><div class=\"p-novel__text\">")
	for p := 1; p <= 3; p++ {
		fmt.Fprintf(&b, "<p>Квалификационная глава %d, абзац %d. Текст детерминирован и пригоден только для офлайн-квалификации.</p>", number, p)
	}
	b.WriteString("</div></div></body></html>")
	_, _ = fmt.Fprint(w, b.String())
}
