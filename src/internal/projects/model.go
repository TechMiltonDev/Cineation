package projects

import "time"

type Project struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Prompt               string    `json:"prompt,omitempty"`
	Script               string    `json:"script,omitempty"`
	Summary              string    `json:"summary,omitempty"`
	HTML                 string    `json:"html,omitempty"`
	Duration             float64   `json:"duration"`
	Width                int       `json:"width"`
	Height               int       `json:"height"`
	FPS                  int       `json:"fps"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
	Version              int       `json:"version"`
	LastModel            string    `json:"lastModel,omitempty"`
	LastProvider         string    `json:"lastProvider,omitempty"`
	LastFallbackAttempts string    `json:"lastFallbackAttempts,omitempty"`
}
type Version struct {
	Version   int       `json:"version"`
	HTML      string    `json:"html"`
	CreatedAt time.Time `json:"createdAt"`
}
