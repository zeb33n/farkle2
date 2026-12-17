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
<!doctype html>
<html lang="en-gb">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <meta name="color-scheme" content="dark light">
    <link rel="icon" href="data:image/svg+xml,&lt;svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22&gt;&lt;text y=%22.9em%22 x=%22-0.2em%22 font-size=%22100%22&gt;🎲&lt;/text&gt;&lt;/svg&gt;">
    <meta name="theme-color" content="#fafafa">
    <title>Farkle 🎲</title>
    <style>
        body {
            font-family: sans-serif;
            background-color: #29264d;
            color: #dfded9;
        }
        @media only screen and (min-width: 51rem) {
            body {
                width: 50rem;
                margin: auto;
                font-size: 2rem;
                letter-spacing: 0.3px;
                line-height: 1.3em;
            }
        }
        h2 {
            margin-top: 2em;
            color: #eeeeee;
        }
        h1 {
            color: #eeeeee;
            margin-top: 1em;
            margin-bottom: 1em;
            text-align: center;
        }
        hr {
            margin-top: 2em;
            margin-bottom: 2em;
        }
        #turn-btns {
            margin-top: 2em;
            text-align: center;
        }
        a.turn-btn {
            border: 4em solid;
            border-width: 5px;
            border-radius: 1em;
            padding: 0.5em;
            background-color: #300030;
            text-decoration: none;
            margin-right: 1em;
            margin-left: 1em;
        }
        a.roll-btn {
            color: orange;
        }
        a.bank-btn {
            color: aqua;
        }
        a.restart-btn {
            color: mediumvioletred;
        }
        #dice {
            font-size: 2.5em;
            text-align: center;
        }
        #roll-score {
            font-size: 1.25em;
        }
        span.current-player-name {
            font-weight: bold;
        }
        span.die {
            border: 2em solid;
            border-width: 5px;
            border-radius: 0.1em;
            padding-right: 0.3em;
            padding-left: 0.3em;
            background-color: #dfded9;
            color: black;
            border-color: #dfded9;
            margin-right: 0.1em;
            margin-left: 0.1em;
        }
        span.scoring {
            box-shadow: 0 0 0.2em 0.1em gold;
        }
        span.score {
            font-family: monospace;
            font-weight: bold;
            font-size: 1.2em;
        }
        #myInput {
            font-size: 1.2em;
        }
        li {
          line-height: 1.6em;
          list-style-type: upper-roman;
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
	roll := ""
	for i, die := range gs.Dice {
		if slices.Contains(gs.ScoringDice, i) {
			roll += fmt.Sprintf("<span class=\"die scoring\">%d</span>", die)
		} else {
			roll += fmt.Sprintf("<span class=\"die\">%d</span>", die)
		}
	}

	players := ""
	for _, e := range gs.Players {
		players += fmt.Sprintf("<p class=\"name-score\"><span class=\"name\">%s</span>: <span class=\"score\">%d</span></p>\n", e.Name, e.Score)
	}
	return fmt.Sprintf(`
<h1>🎲🎲🎲 Farkle 🎲🎲🎲</h1>
<hr>
<p id="current-player">Current Player: <span class="current-player-name">%s</span></p>
<p id="dice">%s</p>
<p id="roll-score-line">Roll Score: <span class="score roll-score">%d</span></p>
<p id="current-score-line">Current Score: <span class="score current-score">%d</span></p>
<p id="turn-btns">
    <a href="%s/roll?%s" class="turn-btn roll-btn" accesskey="r">🎲 Roll</a>
    <a href="%s/bank?%s" class="turn-btn bank-btn" accesskey="b">🏦 Bank</a>
    <a href="%s" class="turn-btn restart-btn" accesskey="q">↩️ Restart</a>
</p>
<hr>
%s
`,
		gs.Players[gs.CurrentPlayer].Name,
		roll,
		gs.RoundScore,
		gs.CurrentScore,
		os.Getenv("SCRIPT_NAME"),
		encodeGamestate(gs),
		os.Getenv("SCRIPT_NAME"),
		encodeGamestate(gs),
		os.Getenv("SCRIPT_NAME"),
		players,
	)
}

func getHtmlFrameLobby(ps []string) string {
	players := ""
	for _, p := range ps {
		players += fmt.Sprintf("<li>%s</li>\n", p)
	}
	var splayers string
	if len(ps) != 0 {
		splayers = "," + encodePlayers(ps)
	} else {
		splayers = ""
	}
	return fmt.Sprintf(
		`
<h1>🎲🎲🎲 Farkle 🎲🎲🎲</h1>
<hr>
<h2>Enter Player Names</h2>
<ol>
%s
</ol>

<input id="myInput" placeholder="Type something, e.g. zeb" />
<a href="%s/ready?%s" class="turn-btn" accesskey="r">▶️ Ready</a>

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
	fmt.Println(HEADER)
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
