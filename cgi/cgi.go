package cgi

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/zeb33n/farkle2/core"
)

var HEADER = `
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <meta name="color-scheme" content="dark light">
    <link rel="icon" href="data:image/svg+xml,&lt;svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22&gt;&lt;text y=%22.9em%22 x=%22-0.2em%22 font-size=%22100%22&gt;🎲&lt;/text&gt;&lt;/svg&gt;">
    <meta name="theme-color" content="#fafafa">
    <title>🎲 Farkle</title>
    <style>
    body {
                font-family: sans-serif;
                font-size: 1rem;
                background-color: #29264d;
                color: #dfded9;
        }
        h2 {
                letter-spacing: 1px;
                margin-top: 2em;
                color: #eeeeee;
        }
        h1 {
                letter-spacing: 1px;
                color: #eeeeee;
        }
    </style>
</head>
`

var FRAME string

type ioCgi struct{}

func (io *ioCgi) AwaitInputPlayer(name string, input *core.GameState) core.MsgTypeC {
	return 0
}

func (io *ioCgi) OutputGamestate(gs *core.GameState) {
	FRAME = getHtmlFrameGame(gs)
}

func (io *ioCgi) OutputTurnChange(gs *core.GameState) {
	FRAME = getHtmlFrameGame(gs)
}

type Input struct {
	Type core.MsgTypeC
	Msg  string
}

func parseCgiInput() (error, Input) {
	var input Input
	msg_type := os.Getenv("PATH_INFO")
	input.Msg = os.Getenv("QUERY_STRING")

	switch msg_type {
	case "/roll":
		input.Type = core.ROLL
	case "/bank":
		input.Type = core.BANK
	case "/name":
		input.Type = core.NAME
	case "":
		input.Type = core.UNREADY
	case "/ready":
		input.Type = core.READY
	default:
		return fmt.Errorf("invalid query string %s", input.Msg), input
	}
	return nil, input
}

func getHtmlFrameGame(gs *core.GameState) string {
	fmt.Println(HEADER)
	roll := ""
	for i, die := range gs.Dice {
		if slices.Contains(gs.ScoringDice, i) {
			roll += fmt.Sprintf("<b>%d</b> ", die)
		} else {
			roll += fmt.Sprintf("%d ", die)
		}
	}

	players := ""
	for _, e := range gs.Players {
		players += fmt.Sprintf("<p>%s: %d</p>\n", e.Name, e.Score)
	}
	return fmt.Sprintf(`
<p>Current Player %s</p>
<p>%s</p>
<p>Roll Score %d Current Score %d</p>
%s
<p>
    <a href="%s/roll?%s">roll</a>
    <a href="%s/bank?%s">bank</a>
    <a href="%s">restart</a>
</p>`,
		gs.Players[gs.CurrentPlayer].Name,
		roll,
		gs.RoundScore,
		gs.CurrentScore,
		players,
		os.Getenv("SCRIPT_NAME"),
		encodeGamestate(gs),
		os.Getenv("SCRIPT_NAME"),
		encodeGamestate(gs),
		os.Getenv("SCRIPT_NAME"),
	)
}

func getHtmlFrameLobby(ps []string) string {
	fmt.Println(HEADER)
	players := ""
	for _, p := range ps {
		players += fmt.Sprintf("<p>%s</p>\n", p)
	}
	var splayers string
	fmt.Println(ps)
	if len(ps) != 0 {
		splayers = "," + encodePlayers(ps)
	} else {
		splayers = ""
	}
	fmt.Println(splayers)
	return fmt.Sprintf(
		`%s

<input id="myInput" placeholder="type something, e.g. zeb" />
<a href="%s/ready?%s">ready</a>

<script>
  document.getElementById("myInput").addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      const value = e.target.value.trim();
      if (value) {
        window.location.href = "%s/name?" + value + "%s";
      }
    }
  });
</script>`,
		players,
		os.Getenv("SCRIPT_NAME"),
		encodePlayers(ps),
		os.Getenv("SCRIPT_NAME"),
		splayers,
	)
}

func newGameState(players []string) core.GameState {
	p := []core.Player{}
	for _, k := range players {
		p = append(p, core.Player{Name: k, Score: 0})
	}
	return core.GameState{
		Dice:          make([]int, 6),
		ScoringDice:   []int{},
		RoundScore:    0,
		CurrentScore:  0,
		CurrentPlayer: 0,
		Players:       p,
	}
}

func encodeGamestate(gs *core.GameState) string {
	data, err := json.Marshal(gs)
	if err != nil {
		fmt.Printf("CGI ERROR:", err)
		os.Exit(1)
	}
	return base64.URLEncoding.EncodeToString(data)
}

func decodeGamestate(s string) core.GameState {
	raw, err := base64.URLEncoding.DecodeString(s)
	if err != nil {
		fmt.Printf("CGI ERROR:", err)
		os.Exit(1)
	}
	gs := core.GameState{}
	err = json.Unmarshal(raw, &gs)
	if err != nil {
		fmt.Printf("CGI ERROR:", err)
		os.Exit(1)
	}
	return gs
}

func encodePlayers(players []string) string {
	if len(players) == 1 {
		return players[0]
	}
	return strings.Join(players, ",")
}

func decodePlayers(s string) []string {
	return strings.Split(s, ",")
}

func cleanupGamestate(g *core.Game, gs *core.GameState) {
	roundScore, numDice, _ := core.Score(gs.Dice)
	gs.Dice = make([]int, numDice)
	if roundScore == 0 {
		gs.CurrentScore = 0
		g.PassTurn(gs)
	}
	if numDice == 0 {
		gs.Dice = make([]int, 6)
	}
}

func CgiRun() {
	io := ioCgi{}
	game := core.Game{IO: &io}
	fmt.Println("Content-Type: text/html\r\n")
	err, input := parseCgiInput()
	if err != nil {
		fmt.Println("CGI ERROR:", err)
		os.Exit(1)
	}
	switch input.Type {
	case core.UNREADY:
		fmt.Println(getHtmlFrameLobby([]string{}))
	case core.NAME:
		players := decodePlayers(input.Msg)
		fmt.Println(getHtmlFrameLobby(players))
	case core.READY:
		players := decodePlayers(input.Msg)
		gs := newGameState(players)
		fmt.Println(getHtmlFrameGame(&gs))
	case core.ROLL:
		gs := decodeGamestate(input.Msg)
		cleanupGamestate(&game, &gs)
		game.TakeTurn(&gs)
		fmt.Println(FRAME)
	case core.BANK:
		fmt.Println()
		gs := decodeGamestate(input.Msg)
		gs.Players[gs.CurrentPlayer].Score += gs.CurrentScore
		game.PassTurn(&gs)
		game.TakeTurn(&gs)
		fmt.Println(FRAME)
	}
}
