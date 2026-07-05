package main

import (
	"fmt"
	"image/color"
	"log"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const playerImageSize = float32(80)

var eliminatedMarkColor = color.NRGBA{R: 220, G: 20, B: 20, A: 255}

// buttonStyle overrides a single button's colors and/or text sizing without
// affecting the rest of the app's theme. A nil bg/fg or zero size leaves the
// underlying theme's value in place, so it composes with widget.Importance
// (e.g. a danger-red button can still be shrunk by setting only textSize).
type buttonStyle struct {
	fyne.Theme
	bg, fg       color.Color
	textSize     float32
	innerPadding float32
}

func (s buttonStyle) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameButton, theme.ColorNameDisabledButton:
		if s.bg != nil {
			return s.bg
		}
	case theme.ColorNameForeground:
		if s.fg != nil {
			return s.fg
		}
	}
	return s.Theme.Color(name, variant)
}

func (s buttonStyle) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		if s.textSize > 0 {
			return s.textSize
		}
	case theme.SizeNameInnerPadding:
		if s.innerPadding > 0 {
			return s.innerPadding
		}
	}
	return s.Theme.Size(name)
}

// styledButton wraps btn so it renders with the given style instead of the
// app's normal theme.
func styledButton(btn *widget.Button, style buttonStyle) fyne.CanvasObject {
	style.Theme = fyne.CurrentApp().Settings().Theme()
	return container.NewThemeOverride(btn, style)
}

// scrollCatcher is a transparent fullscreen overlay that captures two-finger
// scroll events from anywhere in the window and forwards them to target.
// Because it implements only desktop.Scrollable (not fyne.Tappable), tap and
// hover events fall through to the widgets underneath it in the stack.
type scrollCatcher struct {
	widget.BaseWidget
	target *container.Scroll
}

func newScrollCatcher(target *container.Scroll) *scrollCatcher {
	s := &scrollCatcher{target: target}
	s.ExtendBaseWidget(s)
	return s
}

func (s *scrollCatcher) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func (s *scrollCatcher) Scrolled(ev *fyne.ScrollEvent) {
	s.target.Scrolled(ev)
}

// BuildUI assembles the full scoreboard window content for the given data,
// saving to dataPath after every change. win is the parent for dialogs
// (e.g. the elimination confirmation).
func BuildUI(data *ScoreData, dataPath string, win fyne.Window) fyne.CanvasObject {
	teamCards := make([]fyne.CanvasObject, len(data.Teams))
	for i, team := range data.Teams {
		teamCards[i] = withTeamBorder(buildTeamCard(data, team, dataPath, win))
	}
	scroll := container.NewScroll(container.NewGridWithColumns(2, teamCards...))
	return container.NewStack(scroll, newScrollCatcher(scroll))
}

// withTeamBorder draws a colored outline on all four sides of a team card.
// widget.Card itself only renders a soft drop shadow, not a border, so this
// is what gives each team a visible boundary.
func withTeamBorder(card fyne.CanvasObject) fyne.CanvasObject {
	th := fyne.CurrentApp().Settings().Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()

	border := canvas.NewRectangle(color.Transparent)
	border.StrokeColor = th.Color(theme.ColorNamePrimary, v)
	border.StrokeWidth = 2
	border.CornerRadius = 6

	return container.NewStack(border, container.NewPadded(card))
}

func buildTeamCard(data *ScoreData, team *Team, dataPath string, win fyne.Window) fyne.CanvasObject {
	today := CurrentEpisode()
	teamScoreLabel := widget.NewLabel(teamScoreText(team, today))

	rows := []fyne.CanvasObject{teamScoreLabel, widget.NewSeparator()}
	for i, player := range team.Players {
		rows = append(rows, buildPlayerRow(data, team, player, dataPath, win, teamScoreLabel))
		if i < len(team.Players)-1 {
			rows = append(rows, widget.NewSeparator())
		}
	}

	content := container.NewVBox(rows...)
	return widget.NewCard(team.Name, "", content)
}

func buildPlayerRow(data *ScoreData, team *Team, player *Player, dataPath string, win fyne.Window, teamScoreLabel *widget.Label) fyne.CanvasObject {
	today := CurrentEpisode()
	image, setEliminatedVisual := buildPlayerImage(player)
	nameLabel := widget.NewLabelWithStyle(player.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	scoreLabel := widget.NewLabel(playerScoreText(player, today))

	save := func() {
		if err := data.Save(dataPath); err != nil {
			log.Println("failed to save score data:", err)
		}
	}

	adjust := func(delta int) {
		date := CurrentEpisode()
		player.AddPoints(date, delta)
		scoreLabel.SetText(playerScoreText(player, date))
		teamScoreLabel.SetText(teamScoreText(team, date))
		save()
	}

	plusOneBtn := widget.NewButton("+1", func() { adjust(1) })
	plusOneBtn.Importance = widget.SuccessImportance

	plusFiveBtn := widget.NewButton("+5", func() { adjust(5) })
	plusFiveBtn.Importance = widget.SuccessImportance

	minusOneBtn := widget.NewButton("-1", func() { adjust(-1) })
	minusOneStyled := styledButton(minusOneBtn, buttonStyle{
		bg: color.Black, fg: color.White, textSize: 10, innerPadding: 2,
	})
	// VBox stretches children to the row's full width, so without this fixed
	// cell the small button would stretch to match the row above it.
	minusOneSmall := container.NewGridWrap(fyne.NewSize(34, 24), minusOneStyled)

	eliminateBtn := widget.NewButton("Eliminated", nil)
	eliminateBtn.Importance = widget.DangerImportance
	eliminateBtn.OnTapped = func() {
		dialog.ShowConfirm("Eliminate player",
			fmt.Sprintf("Mark %s as eliminated? This cannot be undone.", player.Name),
			func(confirmed bool) {
				if !confirmed {
					return
				}
				player.Eliminated = true
				setEliminatedVisual(true)
				eliminateBtn.Disable()
				save()
			}, win)
	}
	if player.Eliminated {
		eliminateBtn.Disable()
	}
	eliminateBtnSmall := styledButton(eliminateBtn, buttonStyle{textSize: 12, innerPadding: 4})

	mainRow := container.NewHBox(plusOneBtn, plusFiveBtn, eliminateBtnSmall)
	buttons := container.NewVBox(mainRow, minusOneSmall)

	info := container.NewVBox(nameLabel, scoreLabel, buttons)
	return container.NewBorder(nil, nil, image, nil, info)
}

// buildPlayerImage returns the player's image (with an elimination overlay
// stacked on top) along with a function that toggles that overlay.
func buildPlayerImage(player *Player) (fyne.CanvasObject, func(eliminated bool)) {
	var img *canvas.Image
	imagePath := fmt.Sprintf("./images/%s.png", player.ID)
	if _, err := os.Stat(imagePath); err == nil {
		img = canvas.NewImageFromFile(imagePath)
	}
	if img == nil {
		img = canvas.NewImageFromResource(theme.AccountIcon())
	}
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(playerImageSize, playerImageSize))

	mark := canvas.NewText("X", eliminatedMarkColor)
	mark.TextStyle = fyne.TextStyle{Bold: true}
	mark.TextSize = playerImageSize * 0.7
	mark.Alignment = fyne.TextAlignCenter
	overlay := container.NewCenter(mark)

	setEliminated := func(eliminated bool) {
		if eliminated {
			img.Translucency = 0.6
		} else {
			img.Translucency = 0
		}
		img.Refresh()
		overlay.Hidden = !eliminated
		overlay.Refresh()
	}
	setEliminated(player.Eliminated)

	return container.NewStack(img, overlay), setEliminated
}

func playerScoreText(player *Player, episode string) string {
	return fmt.Sprintf("This episode: %d   Season total: %d", player.EpisodeScore(episode), player.SeasonTotal())
}

func teamScoreText(team *Team, episode string) string {
	return fmt.Sprintf("This episode: %d   Season total: %d", team.EpisodeTotal(episode), team.SeasonTotal())
}
