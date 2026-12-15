package gameWatcher

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/SeaweedbrainCY/nhl-automation/configuration"
	"github.com/SeaweedbrainCY/nhl-automation/notification"
)

type Team struct {
	Abbrev string `json:"abbrev"`
	Score  int    `json:"score"`
}

type Game struct {
	Start time.Time `json:"startTimeUTC"`
	State string    `json:"gameState"`
	Home  Team      `json:"homeTeam"`
	Away  Team      `json:"awayTeam"`
}

func (g Game) score(conf configuration.Conf) int {
	if g.Home.Abbrev == conf.TeamAbbrName {
		return g.Home.Score
	}
	return g.Away.Score
}

func (g Game) IsOver() bool {
	return g.State == "OFF" || g.State == "FINAL"
}

// returns today's game for our team, or nil if there is none
func FindGame(conf configuration.Conf) (*Game, error) {
	resp, err := http.Get("https://api-web.nhle.com/v1/score/now")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nhl api returned %s: %s", resp.Status, string(rawBody))
	}

	var data struct {
		Games []Game `json:"games"`
	}
	if err := json.Unmarshal(rawBody, &data); err != nil {
		return nil, fmt.Errorf("failed to decode nhl api response as json: %w; body: %s", err, string(rawBody))
	}

	for _, g := range data.Games {
		if g.Home.Abbrev == conf.TeamAbbrName || g.Away.Abbrev == conf.TeamAbbrName {
			return &g, nil
		}
	}
	return nil, nil
}

func goal(conf configuration.Conf) {
	log.Println("GOAL!")
	resp, err := http.Post(conf.GoalWebhookURL, "application/json", nil)
	if err != nil {
		log.Println("webhook error:", err)
		notification.NotifyError("An error happened while notifying HA of a goal", err.Error(), conf)
		return
	}
	resp.Body.Close()
}

// polls every xs until the game is over (max 5h)
func Watch(conf configuration.Conf) {
	log.Printf("Watching the game. Update every %ss\n", strconv.Itoa(conf.CheckIntervalTimeSecond))
	resp, err := http.Post(conf.GameStartWebhookURL, "application/json", nil)
	if err != nil {
		log.Println("webhook error:", err)
		notification.NotifyError("An error happened while notifying HA of a game start", err.Error(), conf)
		return
	}
	resp.Body.Close()
	last := -1
	deadline := time.Now().Add(5 * time.Hour)

	for time.Now().Before(deadline) {
		time.Sleep(time.Duration(conf.CheckIntervalTimeSecond) * time.Second)

		game, err := FindGame(conf)
		if err != nil {
			notification.NotifyError("[Watching a game] An error happened while searching for games", err.Error(), conf)
		}
		if game == nil {
			continue
		}

		s := game.score(conf)
		if last >= 0 && s > last {
			goal(conf)
		}
		last = s

		if game.IsOver() {
			log.Println("Game is over")
			return
		}
	}
}
