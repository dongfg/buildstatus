package lib

import (
	"encoding/json"
	"os"

	"resty.dev/v3"
)

type VercelPlatform struct {
	apiURL string
	c      *resty.Client
}

func NewVercelPlatform() *VercelPlatform {
	c := resty.New()
	c.SetDebug(os.Getenv("VERBOSE") == "true")
	c.SetHeader("Accept", "application/json")
	return &VercelPlatform{
		apiURL: os.Getenv("VERCEL_PROJECTS_API"),
		c:      c,
	}
}

func (p *VercelPlatform) Platform() Platform {
	return "Vercel"
}
func (p *VercelPlatform) FetchProjects() ([]Project, error) {
	var projects []Project
	resp, err := p.c.R().
		Get(p.apiURL)
	if err != nil {
		return projects, err
	}
	json.Unmarshal([]byte(resp.String()), &projects)
	return projects, nil
}
