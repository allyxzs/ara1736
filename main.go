package main

import ("encoding/json"; "fmt"; "os")

func main() {
	args := []string{}
	for _, a := range os.Args[1:] { if len(a) < 7 || a[:7] != "--lang=" { args = append(args, a) } }
	if len(args) == 0 { fmt.Println("usage: ara1736 demo|plan <file.json>|grafico [path]|serve|--version"); os.Exit(2) }
	switch args[0] {
	case "--version", "version": fmt.Println("ara1736 " + Version)
	case "demo": printResult(DemoInput())
	case "plan":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "missing file"); os.Exit(2) }
		data, err := os.ReadFile(args[1]); if err != nil { fatal(err) }
		var in Input; if err := json.Unmarshal(data, &in); err != nil { fatal(err) }
		printResult(in)
	case "grafico":
		path := "assets/grafico.svg"; if len(args) > 1 { path = args[1] }
		if err := os.WriteFile(path, []byte(GraficoSVG()), 0644); err != nil { fatal(err) }
		fmt.Println("wrote " + path)
	case "serve": if err := serve(); err != nil { fatal(err) }
	default: fmt.Fprintln(os.Stderr, "unknown command " + args[0]); os.Exit(2)
	}
}
func printResult(in Input) {
	res, err := Analyze(in); if err != nil { fatal(err) }
	enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  "); _ = enc.Encode(res) }
func fatal(err error) { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
