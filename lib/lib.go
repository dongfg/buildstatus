package lib

import "time"

type Platform string

const (
	Github     Platform = "Github"
	CNB        Platform = "CNB"
	Vercel     Platform = "Vercel"
	Cloudflare Platform = "Cloudflare"
)

type BuildStatus string

const (
	Success BuildStatus = "success"
	Failure BuildStatus = "failure"
	Running BuildStatus = "running"
	Pending BuildStatus = "pending"
)

type Build struct {
	ID         string      `json:"id"`
	Link       string      `json:"link"`
	Platform   Platform    `json:"Platform"`
	Repository string      `json:"repository"`
	Branch     string      `json:"branch"`
	Status     BuildStatus `json:"status"`
	Timestamp  time.Time   `json:"timestamp"`
	Duration   int64       `json:"duration"`
	Commit     string      `json:"commit"`
}

type Project struct {
	ID           string   `json:"id"`
	Link         string   `json:"link"`
	Name         string   `json:"name"`
	Platform     Platform `json:"platform"`
	LatestBuild  Build    `json:"latestBuild"`
	RecentBuilds []Build  `json:"recentBuilds"`
	AvgDuration  int      `json:"avgDuration"`
	SuccessRate  int      `json:"successRate"`
}

type PlatformApi interface {
	Platform() Platform
	FetchProjects() ([]Project, error)
}

type ProgressFunc func(message string)

type ProgressPlatformApi interface {
	PlatformApi
	FetchProjectsWithProgress(progress ProgressFunc) ([]Project, error)
}
