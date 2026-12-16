package main

import (
	"fmt"
	"log"
	"time"

	"github.com/SeaweedbrainCY/nhl-automation/configuration"
	"github.com/SeaweedbrainCY/nhl-automation/gameWatcher"
	"github.com/SeaweedbrainCY/nhl-automation/notification"
)

var Version = "dev" // Will be set during build time

func main() {
	fmt.Println("Starting NHL automation - Version:", Version)
	conf := configuration.LoadConf()
	fmt.Printf("Watching %s team\n", conf.TeamAbbrName)
	for {
		game, err := gameWatcher.FindGame(conf)
		if err != nil {
			log.Println("Findgame error:", err)
			notification.NotifyError("An error happened while searching for games. Retrying in 30min. Error:", err.Error(), conf)
			time.Sleep(30 * time.Minute)
			continue
		}

		// no game today, or already finished: check again in 1h
		if game == nil || game.IsOver() {
			log.Println("No game today or game is already over. Checking again in 1h.")
			time.Sleep(time.Hour)
			continue
		}

		log.Printf("Game found %s vs %s", game.Home.Abbrev, game.Away.Abbrev)

		// game today: sleep until it starts, then watch it
		if wait := time.Until(game.Start); wait > 0 {
			log.Println("next game in", wait)
			time.Sleep(wait)
		}
		gameWatcher.Watch(conf)
	}
}
