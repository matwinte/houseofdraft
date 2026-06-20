package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Player is a single drafted player on a team.
type Player struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	ImageName     string         `json:"imageName"`
	EpisodeScores map[string]int `json:"episodeScores"`
	Eliminated    bool           `json:"eliminated"`
}

// EpisodeScore returns the points earned on the given episode date (YYYY-MM-DD).
func (p *Player) EpisodeScore(date string) int {
	return p.EpisodeScores[date]
}

// SeasonTotal returns the player's points across every episode.
func (p *Player) SeasonTotal() int {
	total := 0
	for _, v := range p.EpisodeScores {
		total += v
	}
	return total
}

// AddPoints adjusts the player's score for the given episode date by delta.
func (p *Player) AddPoints(date string, delta int) {
	if p.EpisodeScores == nil {
		p.EpisodeScores = make(map[string]int)
	}
	p.EpisodeScores[date] += delta
}

// Team is a group of drafted players.
type Team struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Players []*Player `json:"players"`
}

// EpisodeTotal returns the team's combined points for the given episode date.
func (t *Team) EpisodeTotal(date string) int {
	total := 0
	for _, p := range t.Players {
		total += p.EpisodeScore(date)
	}
	return total
}

// SeasonTotal returns the team's combined points across every episode.
func (t *Team) SeasonTotal() int {
	total := 0
	for _, p := range t.Players {
		total += p.SeasonTotal()
	}
	return total
}

// ScoreData is the top-level JSON document.
type ScoreData struct {
	Teams []*Team `json:"teams"`
}

// CurrentEpisode returns today's date as the active episode key.
func CurrentEpisode() string {
	return time.Now().Format("2006-01-02")
}

// LoadData reads the score data from path.
func LoadData(path string) (*ScoreData, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var data ScoreData
	if err := json.Unmarshal(bytes, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// Save writes the score data to path, replacing the file atomically so a
// crash mid-write (this saves after every button click) can't corrupt it.
func (d *ScoreData) Save(path string) error {
	bytes, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "data-*.json.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(bytes); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, path)
}
