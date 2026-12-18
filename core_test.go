package main

import "testing"

func TestDemoLineup(t *testing.T) {
	r, err := Analyze(DemoInput()); if err != nil { t.Fatal(err) }
	if len(r.Rows) != 9 || r.Metrics.M2 != "9/9" || r.Metrics.M3 != "3" { t.Fatalf("bad demo %+v", r.Metrics) }
	if r.Rows[0].Label[3:] != "Fabi (SS)" && r.Rows[0].Label[3:] != "Duda (2B)" { t.Fatalf("leadoff %s", r.Rows[0].Label) }
}
func TestScoreFormula(t *testing.T) {
	if got := Score(Player{OBP: 0.4, SLG: 0.5, Speed: 8, Defense: 9}); got != 57.5 { t.Fatalf("score %v", got) }
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(Input{Players: DemoInput().Players[:8]}); err == nil { t.Fatal("expected error <9") }
	bad := DemoInput(); bad.Players[0].Pos = "XX"
	if _, err := Analyze(bad); err == nil { t.Fatal("expected bad pos error") }
	bad2 := DemoInput(); bad2.Players[0].OBP = 2
	if _, err := Analyze(bad2); err == nil { t.Fatal("expected range error") }
}
func TestMissingPosition(t *testing.T) {
	in := DemoInput()
	for i := range in.Players { if in.Players[i].Pos == "RF" { in.Players[i].Pos = "LF" } }
	if _, err := Analyze(in); err == nil { t.Fatal("expected coverage error") }
}
