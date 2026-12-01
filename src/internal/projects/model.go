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
	Version              int       `json:"version"`
	Name                 string    `json:"name"`
	Prompt               string    `json:"prompt,omitempty"`
	Script               string    `json:"script,omitempty"`
	Summary              string    `json:"summary,omitempty"`
	HTML                 string    `json:"html"`
	Duration             float64   `json:"duration"`
	Width                int       `json:"width"`
	Height               int       `json:"height"`
	FPS                  int       `json:"fps"`
	LastModel            string    `json:"lastModel,omitempty"`
	LastProvider         string    `json:"lastProvider,omitempty"`
	LastFallbackAttempts string    `json:"lastFallbackAttempts,omitempty"`
	CreatedAt            time.Time `json:"createdAt"`
}

func Snapshot(p *Project) Version {
	return Version{
		Version: p.Version, Name: p.Name, Prompt: p.Prompt, Script: p.Script,
		Summary: p.Summary, HTML: p.HTML, Duration: p.Duration,
		Width: p.Width, Height: p.Height, FPS: p.FPS,
		LastModel: p.LastModel, LastProvider: p.LastProvider,
		LastFallbackAttempts: p.LastFallbackAttempts, CreatedAt: time.Now().UTC(),
	}
}

func (v Version) Apply(p *Project) {
	p.Name, p.Prompt, p.Script, p.Summary, p.HTML = v.Name, v.Prompt, v.Script, v.Summary, v.HTML
	p.Duration, p.Width, p.Height, p.FPS = v.Duration, v.Width, v.Height, v.FPS
	p.LastModel, p.LastProvider, p.LastFallbackAttempts = v.LastModel, v.LastProvider, v.LastFallbackAttempts
}
