package handler

import (
	"buildstatus/lib"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/samber/lo"
)

var (
	cnb        = lib.NewCNBPlatform()
	github     = lib.NewGithubPlatform()
	vercel     = lib.NewVercelPlatform()
	cloudflare = lib.NewCloudflarePlatform()
)

type ProjectList struct {
	Projects     []lib.Project `json:"projects"`
	LastModified time.Time     `json:"lastModified"`
}

var (
	redisClient *redis.Client
	redisInit   bool
	ctx         = context.Background()
)

func init() {
	opts, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err == nil {
		redisClient = redis.NewClient(opts)
		if err := redisClient.Ping(ctx).Err(); err == nil {
			redisInit = true
		}
	}
}

func fetchProjectsWithCache(platformApi lib.PlatformApi, refresh bool) (ProjectList, error) {
	platform := platformApi.Platform()

	if !redisInit {
		projects, err := platformApi.FetchProjects()
		if err != nil {
			fmt.Printf("[%s] Redis 错误, Http 错误\n", platform)
			return ProjectList{}, err
		}
		fmt.Printf("[%s] Redis 错误, Http 成功\n", platform)
		return ProjectList{
			Projects:     projects,
			LastModified: time.Now(),
		}, nil
	}
	pl := ProjectList{
		LastModified: time.Now(),
	}
	var raw []byte
	var err error
	if !refresh {
		raw, err = redisClient.Get(ctx, fmt.Sprintf("BUILD_STATUS_%s", platform)).Bytes()
	}
	if err != nil || refresh {
		projects, err := platformApi.FetchProjects()
		if err != nil {
			fmt.Printf("[%s] Redis 正常, Http 错误\n", platform)
			return ProjectList{}, err
		}
		pl.Projects = projects
		newRaw, _ := json.Marshal(pl)
		redisClient.Set(ctx, fmt.Sprintf("BUILD_STATUS_%s", platform), newRaw, 0)
		fmt.Printf("[%s] Redis 正常, 更新缓存\n", platform)
		return pl, nil
	}
	json.Unmarshal(raw, &pl)
	fmt.Printf("[%s] Redis 正常, 读取缓存\n", platform)
	return pl, nil
}

func Handler(w http.ResponseWriter, r *http.Request) {
	platforms := []lib.PlatformApi{cnb, github, vercel, cloudflare}

	query := r.URL.Query()
	platform := query.Get("platform")
	refresh := query.Get("refresh") == "true"
	platforms = lo.Filter(platforms, func(p lib.PlatformApi, _ int) bool {
		return platform == "" || platform == "all" || string(p.Platform()) == platform
	})

	var (
		wg           sync.WaitGroup
		mu           sync.Mutex
		projects     []lib.Project
		lastModified time.Time
	)

	for _, p := range platforms {
		wg.Add(1)
		platformApi := p // 捕获循环变量，避免goroutine复用
		go func() {
			defer wg.Done()

			pl, err := fetchProjectsWithCache(platformApi, refresh)
			if err != nil {
				return
			}

			pjs := pl.Projects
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
				pj.RecentBuilds = slices.SortedFunc(slices.Values(pj.RecentBuilds), func(b1, b2 lib.Build) int {
					return b1.Timestamp.Compare(b2.Timestamp)
				})
			}

			mu.Lock()
			defer mu.Unlock()
			if pl.LastModified.After(lastModified) {
				lastModified = pl.LastModified
			}
			projects = append(projects, pjs...)
		}()
	}

	wg.Wait()

	projects = slices.SortedFunc(slices.Values(projects), func(p1, p2 lib.Project) int {
		return p2.LatestBuild.Timestamp.Compare(p1.LatestBuild.Timestamp)
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ProjectList{
		Projects:     projects,
		LastModified: lastModified,
	})
}
