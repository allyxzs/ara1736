package main

import ("encoding/json"; "fmt"; "io"; "net/http")

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8"); fmt.Fprint(w, paginaHTML) })
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1736","porta":17360}`) })
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, _ := Analyze(DemoInput()); writeJSON(w, res) })
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		var in Input
		if err := json.Unmarshal(body, &in); err != nil { writeErr(w, err); return }
		res, err := Analyze(in); if err != nil { writeErr(w, err); return }
		writeJSON(w, res) })
	return mux
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json"); enc := json.NewEncoder(w); enc.SetIndent("", "  "); _ = enc.Encode(v) }
func writeErr(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(400)
	fmt.Fprintf(w, `{"error":%q}`, err.Error()) }
func serve() error {
	fmt.Printf("ARA 1736 Softball Lineup Planner at http://127.0.0.1:17360/\n")
	return http.ListenAndServe("127.0.0.1:17360", handler()) }
