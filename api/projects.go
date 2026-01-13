package handler

import (
	"buildstatus/lib"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/samber/lo"
)

var (
	cnb    = lib.NewCNBPlatform()
	github = lib.NewGithubPlatform()
)

func Handler(w http.ResponseWriter, r *http.Request) {
	platforms := []lib.PlatformApi{cnb, github}

	query := r.URL.Query()
	platform := query.Get("platform")
	platforms = lo.Filter(platforms, func(p lib.PlatformApi, _ int) bool {
		return platform == "" || string(p.Platform()) == platform
	})

	var projects []lib.Project

	for _, p := range platforms {
		pjs, err := p.FetchProjects()
		if err != nil {
			continue
		}
		for i := range pjs {
			pj := &pjs[i]
			builds := pj.RecentBuilds
			sum := lo.SumBy(builds, func(b lib.Build) int {
				return int(b.Duration)
			})
			success := lo.Filter(builds, func(b lib.Build, _ int) bool {
				return b.Status == lib.Success
			})
			rate := (float64(len(success)) / float64(len(builds))) * 100
			pj.AvgDuration = sum / len(builds)
			pj.SuccessRate = int(rate)
		}
		projects = append(projects, pjs...)
	}

	projects = slices.SortedFunc(slices.Values(projects), func(p1, p2 lib.Project) int {
		return p1.LatestBuild.Timestamp.Compare(p2.LatestBuild.Timestamp)
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(projects)
}
