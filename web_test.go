package main

import ("net/http"; "net/http/httptest"; "os"; "strings"; "testing")

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{"/api/health": `"agente":"ara1736"`, "/api/demo": `"headline"`} {
		rec := httptest.NewRecorder(); handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) { t.Fatalf("%s %d %s", path, rec.Code, rec.Body) }
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1736-lang"} {
		if !strings.Contains(paginaHTML, s) { t.Fatalf("page missing %s", s) } }
	for _, k := range []string{`"tagline"`, `"runDemo"`, `"analyze"`, `"m1"`, `"limits"`} {
		if c := strings.Count(paginaHTML, k+":"); c != 3 { t.Fatalf("key %s in %d dictionaries", k, c) } }
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "#fb923c") { t.Fatal("grafico") } }
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		for _, l := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), l) { t.Fatalf("%s missing %s", f, l) } } }
}
var _ = http.MethodGet
