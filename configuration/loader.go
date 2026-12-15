package configuration

import (
	"log"
	"os"
	"strconv"
)

type Conf struct {
	GameStartWebhookURL     string
	GoalWebhookURL          string
	ShoutrrrNotificationURL string
	TeamAbbrName            string
	CheckIntervalTimeSecond int
}

func LoadConf() Conf {
	gameStartWebhookURL := os.Getenv("GAME_START_WEBHOOK_URL")
	if gameStartWebhookURL == "" {
		log.Fatal("GAME_START_WEBHOOK_URL is empty.")
	}

	goalWebhookURL := os.Getenv("GOAL_WEBHOOK_URL")
	if goalWebhookURL == "" {
		log.Fatal("GOAL_WEBHOOK_URL is empty.")
	}

	shoutrrrURL := os.Getenv("SHOUTRRR_NOTIFICATION_URL")
	if shoutrrrURL == "" {
		log.Fatal("SHOUTRRR_NOTIFICATION_URL is empty.")
	}

	goWebhookToken := os.Getenv("GOWEBHOOK_TOKEN")
	if goWebhookToken == "" {
		log.Fatal("GOWEBHOOK_TOKEN is empty.")
	}

	teamAbbrName := os.Getenv("TEAM_ABBR_NAME")
	if teamAbbrName == "" {
		log.Fatal("TEAM_ABBR_NAME is empty.")
	}

	checkIntervalTimeSecond := 5
	checkIntervalTimeSecondStr := os.Getenv("CHECK_INTERVAL_TIME_SECOND")
	if checkIntervalTimeSecondStr != "" {
		number, err := strconv.Atoi(checkIntervalTimeSecondStr)
		if err != nil {
			checkIntervalTimeSecond = number
		}
	}

	return Conf{
		GameStartWebhookURL:     gameStartWebhookURL,
		GoalWebhookURL:          goalWebhookURL,
		ShoutrrrNotificationURL: shoutrrrURL,
		TeamAbbrName:            teamAbbrName,
		CheckIntervalTimeSecond: checkIntervalTimeSecond,
	}
}
