package main

import ("encoding/json"; "fmt"; "math"; "sort")

const Agent = "ara1736"
const Port = 17360
const Version = "1.0.0"

type Metrics struct { M1 string `json:"m1"`; M2 string `json:"m2"`; M3 string `json:"m3"` }
type Row struct { Label string `json:"label"`; Value float64 `json:"value"`; Note string `json:"note"` }
type Result struct {
	Agent string `json:"agent"`; Headline string `json:"headline"`
	Metrics Metrics `json:"metrics"`; Rows []Row `json:"rows"`; Warnings []string `json:"warnings"`
}
const demoJSON = `{
 "players": [
  {
   "name": "Ana",
   "pos": "P",
   "obp": 0.31,
   "slg": 0.38,
   "speed": 5,
   "defense": 9
  },
  {
   "name": "Bia",
   "pos": "C",
   "obp": 0.36,
   "slg": 0.52,
   "speed": 4,
   "defense": 9
  },
  {
   "name": "Cris",
   "pos": "1B",
   "obp": 0.39,
   "slg": 0.61,
   "speed": 3,
   "defense": 7
  },
  {
   "name": "Duda",
   "pos": "2B",
   "obp": 0.42,
   "slg": 0.44,
   "speed": 9,
   "defense": 8
  },
  {
   "name": "Eva",
   "pos": "3B",
   "obp": 0.35,
   "slg": 0.55,
   "speed": 5,
   "defense": 8
  },
  {
   "name": "Fabi",
   "pos": "SS",
   "obp": 0.4,
   "slg": 0.47,
   "speed": 10,
   "defense": 10
  },
  {
   "name": "Gabi",
   "pos": "LF",
   "obp": 0.33,
   "slg": 0.49,
   "speed": 7,
   "defense": 6
  },
  {
   "name": "Hana",
   "pos": "CF",
   "obp": 0.38,
   "slg": 0.46,
   "speed": 10,
   "defense": 9
  },
  {
   "name": "Iris",
   "pos": "RF",
   "obp": 0.34,
   "slg": 0.58,
   "speed": 6,
   "defense": 7
  },
  {
   "name": "Ju",
   "pos": "SS",
   "obp": 0.29,
   "slg": 0.35,
   "speed": 8,
   "defense": 7
  },
  {
   "name": "Kika",
   "pos": "CF",
   "obp": 0.3,
   "slg": 0.4,
   "speed": 9,
   "defense": 6
  },
  {
   "name": "Lara",
   "pos": "1B",
   "obp": 0.27,
   "slg": 0.33,
   "speed": 4,
   "defense": 6
  }
 ]
}`

type Player struct {
	Name string `json:"name"`; Pos string `json:"pos"`
	OBP float64 `json:"obp"`; SLG float64 `json:"slg"`
	Speed float64 `json:"speed"`; Defense float64 `json:"defense"`
}
type Input struct { Players []Player `json:"players"` }
func Score(p Player) float64 { return math.Round((60*p.OBP + 25*p.SLG + 1.5*p.Speed + 1.0*p.Defense)*10) / 10 }
var positions = []string{"P","C","1B","2B","3B","SS","LF","CF","RF"}
func Analyze(in Input) (Result, error) {
	if len(in.Players) < 9 { return Result{}, fmt.Errorf("need at least 9 players, got %d", len(in.Players)) }
	valid := map[string]bool{}; for _, p := range positions { valid[p] = true }
	for _, p := range in.Players {
		if p.Name == "" || !valid[p.Pos] { return Result{}, fmt.Errorf("invalid player or position: %q %q", p.Name, p.Pos) }
		if p.OBP < 0 || p.OBP > 1 || p.SLG < 0 || p.SLG > 4 || p.Speed < 0 || p.Speed > 10 || p.Defense < 0 || p.Defense > 10 {
			return Result{}, fmt.Errorf("stats out of range for %s", p.Name) }
	}
	// Best glove per position starts; batting order then ranks starters by score,
	// with the best OBP+speed blend leading off.
	best := map[string]Player{}
	for _, p := range in.Players { if cur, ok := best[p.Pos]; !ok || Score(p) > Score(cur) { best[p.Pos] = p } }
	var starters []Player; covered := 0
	for _, pos := range positions { if p, ok := best[pos]; ok { starters = append(starters, p); covered++ } }
	if len(starters) < 9 { return Result{}, fmt.Errorf("only %d of 9 positions covered", covered) }
	sort.Slice(starters, func(i, j int) bool { return Score(starters[i]) > Score(starters[j]) })
	lead := 0
	for i, p := range starters { if p.OBP*100+p.Speed*2 > starters[lead].OBP*100+starters[lead].Speed*2 { lead = i } }
	order := append([]Player{starters[lead]}, append(append([]Player{}, starters[:lead]...), starters[lead+1:]...)...)
	total := 0.0; rows := []Row{}
	for i, p := range order { total += Score(p)
		rows = append(rows, Row{Label: fmt.Sprintf("%d. %s (%s)", i+1, p.Name, p.Pos), Value: Score(p),
			Note: fmt.Sprintf("OBP %.3f SLG %.3f SPD %.0f DEF %.0f", p.OBP, p.SLG, p.Speed, p.Defense)}) }
	bench := len(in.Players) - 9
	warn := []string{}
	if bench == 0 { warn = append(warn, "No bench: any absence leaves a position empty.") }
	return Result{Agent: Agent, Headline: fmt.Sprintf("Leadoff %s, cleanup %s, %d on the bench.", order[0].Name, order[3].Name, bench),
		Metrics: Metrics{M1: fmt.Sprintf("%.1f", total/9), M2: fmt.Sprintf("%d/9", covered), M3: fmt.Sprint(bench)},
		Rows: rows, Warnings: warn}, nil
}
func DemoInput() Input { var in Input; _ = json.Unmarshal([]byte(demoJSON), &in); return in }
