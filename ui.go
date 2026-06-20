package main

import (
	"fmt"
	"log"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const playerImageSize = float32(80)

// BuildUI assembles the full scoreboard window content for the given data,
// saving to dataPath after every score change.
func BuildUI(data *ScoreData, dataPath string) fyne.CanvasObject {
	teamCards := make([]fyne.CanvasObject, len(data.Teams))
	for i, team := range data.Teams {
		teamCards[i] = buildTeamCard(data, team, dataPath)
	}
	return container.NewGridWithColumns(2, teamCards...)
}

func buildTeamCard(data *ScoreData, team *Team, dataPath string) fyne.CanvasObject {
	today := CurrentEpisode()
	teamScoreLabel := widget.NewLabel(teamScoreText(team, today))

	rows := []fyne.CanvasObject{teamScoreLabel, widget.NewSeparator()}
	for i, player := range team.Players {
		rows = append(rows, buildPlayerRow(data, team, player, dataPath, teamScoreLabel))
		if i < len(team.Players)-1 {
			rows = append(rows, widget.NewSeparator())
		}
	}

	content := container.NewVBox(rows...)
	return widget.NewCard(team.Name, "", content)
}

func buildPlayerRow(data *ScoreData, team *Team, player *Player, dataPath string, teamScoreLabel *widget.Label) fyne.CanvasObject {
	today := CurrentEpisode()
	image := playerImage(player)
	nameLabel := widget.NewLabelWithStyle(player.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	scoreLabel := widget.NewLabel(playerScoreText(player, today))

	adjust := func(delta int) {
		date := CurrentEpisode()
		player.AddPoints(date, delta)
		scoreLabel.SetText(playerScoreText(player, date))
		teamScoreLabel.SetText(teamScoreText(team, date))
		if err := data.Save(dataPath); err != nil {
			log.Println("failed to save score data:", err)
		}
	}

	buttons := container.NewHBox(
		widget.NewButton("+1", func() { adjust(1) }),
		widget.NewButton("+10", func() { adjust(10) }),
		widget.NewButton("-1", func() { adjust(-1) }),
		widget.NewButton("-10", func() { adjust(-10) }),
	)

	info := container.NewVBox(nameLabel, scoreLabel, buttons)
	return container.NewBorder(nil, nil, image, nil, info)
}

func playerImage(player *Player) fyne.CanvasObject {
	var img *canvas.Image
	if player.ImageName != "" {
		imagePath := fmt.Sprintf("./images/%s", player.ImageName)
		if _, err := os.Stat(imagePath); err == nil {
			img = canvas.NewImageFromFile(imagePath)
		}
	}
	if img == nil {
		img = canvas.NewImageFromResource(theme.AccountIcon())
	}
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(playerImageSize, playerImageSize))
	return img
}

func playerScoreText(player *Player, episode string) string {
	return fmt.Sprintf("This episode: %d   Season total: %d", player.EpisodeScore(episode), player.SeasonTotal())
}

func teamScoreText(team *Team, episode string) string {
	return fmt.Sprintf("This episode: %d   Season total: %d", team.EpisodeTotal(episode), team.SeasonTotal())
}
