package handler

import (
	"buildstatus/lib"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/samber/lo"
)

const (
	refreshJobTTL   = 15 * time.Minute
	maxPlatformLogs = 100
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

type RefreshLog struct {
	Time    time.Time `json:"time"`
	Message string    `json:"message"`
}

type PlatformProgress struct {
	Platform   string       `json:"platform"`
	Status     string       `json:"status"`
	StartedAt  *time.Time   `json:"startedAt,omitempty"`
	FinishedAt *time.Time   `json:"finishedAt,omitempty"`
	DurationMs int64        `json:"durationMs,omitempty"`
	Projects   int          `json:"projects,omitempty"`
	Builds     int          `json:"builds,omitempty"`
	Error      string       `json:"error,omitempty"`
	Logs       []RefreshLog `json:"logs"`
}

type RefreshJob struct {
	ID         string             `json:"id"`
	Status     string             `json:"status"`
	StartedAt  time.Time          `json:"startedAt"`
	FinishedAt *time.Time         `json:"finishedAt,omitempty"`
	Platforms  []PlatformProgress `json:"platforms"`
}

var (
	redisClient *redis.Client
	redisInit   bool
	ctx         = context.Background()

	jobsMu sync.Mutex
	jobs   = map[string]*RefreshJob{}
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

func refreshJobKey(id string) string {
	return "BUILD_STATUS_REFRESH_JOB_" + id
}

func validJobID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !isAlphaNum && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func newRefreshJobID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func findPlatformProgress(job *RefreshJob, platform string) *PlatformProgress {
	for i := range job.Platforms {
		if job.Platforms[i].Platform == platform {
			return &job.Platforms[i]
		}
	}
	return nil
}

func appendPlatformLog(progress *PlatformProgress, message string) {
	progress.Logs = append(progress.Logs, RefreshLog{
		Time:    time.Now(),
		Message: message,
	})
	if len(progress.Logs) > maxPlatformLogs {
		progress.Logs = progress.Logs[len(progress.Logs)-maxPlatformLogs:]
	}
}

func persistJobLocked(job *RefreshJob) {
	if !redisInit {
		return
	}
	raw, err := json.Marshal(job)
	if err != nil {
		return
	}
	if err := redisClient.Set(ctx, refreshJobKey(job.ID), raw, refreshJobTTL).Err(); err != nil {
		fmt.Printf("[refresh] 保存刷新进度失败: %v\n", err)
	}
}

func createRefreshJob(id string, platforms []lib.PlatformApi) *RefreshJob {
	now := time.Now()
	job := &RefreshJob{
		ID:        id,
		Status:    "running",
		StartedAt: now,
		Platforms: make([]PlatformProgress, 0, len(platforms)),
	}
	for _, p := range platforms {
		progress := PlatformProgress{
			Platform: string(p.Platform()),
			Status:   "pending",
		}
		appendPlatformLog(&progress, "等待刷新")
		job.Platforms = append(job.Platforms, progress)
	}

	jobsMu.Lock()
	defer jobsMu.Unlock()
	for key, old := range jobs {
		if time.Since(old.StartedAt) > refreshJobTTL {
			delete(jobs, key)
		}
	}
	jobs[id] = job
	persistJobLocked(job)
	return job
}

func updateRefreshJob(id string, update func(*RefreshJob)) {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	job, ok := jobs[id]
	if !ok {
		return
	}
	update(job)
	persistJobLocked(job)
}

func cloneRefreshJob(job *RefreshJob) *RefreshJob {
	raw, err := json.Marshal(job)
	if err != nil {
		return nil
	}
	var clone RefreshJob
	if err := json.Unmarshal(raw, &clone); err != nil {
		return nil
	}
	return &clone
}

func getRefreshJob(id string) (*RefreshJob, bool) {
	if redisInit {
		raw, err := redisClient.Get(ctx, refreshJobKey(id)).Bytes()
		if err != nil {
			return nil, false
		}
		var job RefreshJob
		if err := json.Unmarshal(raw, &job); err != nil {
			return nil, false
		}
		return &job, true
	}

	jobsMu.Lock()
	defer jobsMu.Unlock()
	job, ok := jobs[id]
	if !ok {
		return nil, false
	}
	clone := cloneRefreshJob(job)
	if clone == nil {
		return nil, false
	}
	return clone, true
}

func fetchPlatformProjects(platformApi lib.PlatformApi, progress lib.ProgressFunc) ([]lib.Project, error) {
	if p, ok := platformApi.(lib.ProgressPlatformApi); ok {
		return p.FetchProjectsWithProgress(progress)
	}
	return platformApi.FetchProjects()
}

func fetchProjectsWithCache(platformApi lib.PlatformApi, refresh bool, progress lib.ProgressFunc) (ProjectList, error) {
	platform := platformApi.Platform()

	if !redisInit {
		projects, err := fetchPlatformProjects(platformApi, progress)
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
		projects, err := fetchPlatformProjects(platformApi, progress)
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

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func hasValidRefreshToken(r *http.Request) bool {
	expected := os.Getenv("REFRESH_API_TOKEN")
	provided := r.Header.Get("X-Refresh-Token")
	if expected == "" || provided == "" {
		return false
	}
	expectedHash := sha256.Sum256([]byte(expected))
	providedHash := sha256.Sum256([]byte(provided))
	return subtle.ConstantTimeCompare(expectedHash[:], providedHash[:]) == 1
}

func Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	query := r.URL.Query()
	if r.Method == http.MethodGet && query.Get("progress") == "true" {
		if !hasValidRefreshToken(r) {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		jobID := query.Get("jobId")
		if !validJobID(jobID) {
			writeJSONError(w, http.StatusBadRequest, "invalid jobId")
			return
		}
		job, ok := getRefreshJob(jobID)
		if !ok {
			writeJSONError(w, http.StatusNotFound, "refresh job not found")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(job)
		return
	}

	if r.Method == http.MethodGet && query.Has("refresh") {
		writeJSONError(w, http.StatusBadRequest, "use POST to refresh")
		return
	}

	refresh := r.Method == http.MethodPost
	if refresh && !hasValidRefreshToken(r) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	platforms := []lib.PlatformApi{cnb, github, vercel, cloudflare}
	platform := query.Get("platform")
	platforms = lo.Filter(platforms, func(p lib.PlatformApi, _ int) bool {
		return platform == "" || platform == "all" || string(p.Platform()) == platform
	})

	jobID := ""
	if refresh {
		jobID = strings.TrimSpace(query.Get("jobId"))
		if jobID != "" && !validJobID(jobID) {
			writeJSONError(w, http.StatusBadRequest, "invalid jobId")
			return
		}
		if jobID == "" {
			jobID = newRefreshJobID()
		}
		createRefreshJob(jobID, platforms)
		w.Header().Set("X-Refresh-Job-Id", jobID)
	}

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
			platformName := string(platformApi.Platform())

			if refresh {
				startedAt := time.Now()
				updateRefreshJob(jobID, func(job *RefreshJob) {
					if progress := findPlatformProgress(job, platformName); progress != nil {
						progress.Status = "running"
						progress.StartedAt = &startedAt
						appendPlatformLog(progress, "开始刷新")
					}
				})
			}

			progressFn := func(message string) {
				if !refresh {
					return
				}
				updateRefreshJob(jobID, func(job *RefreshJob) {
					if progress := findPlatformProgress(job, platformName); progress != nil {
						appendPlatformLog(progress, message)
					}
				})
			}

			pl, err := fetchProjectsWithCache(platformApi, refresh, progressFn)
			if err != nil {
				if refresh {
					finishedAt := time.Now()
					updateRefreshJob(jobID, func(job *RefreshJob) {
						if progress := findPlatformProgress(job, platformName); progress != nil {
							progress.Status = "failed"
							progress.FinishedAt = &finishedAt
							progress.Error = err.Error()
							if progress.StartedAt != nil {
								progress.DurationMs = finishedAt.Sub(*progress.StartedAt).Milliseconds()
							}
							appendPlatformLog(progress, "刷新失败: "+err.Error())
						}
					})
				}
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

			totalBuilds := lo.SumBy(pjs, func(pj lib.Project) int {
				return len(pj.RecentBuilds)
			})

			mu.Lock()
			if pl.LastModified.After(lastModified) {
				lastModified = pl.LastModified
			}
			projects = append(projects, pjs...)
			mu.Unlock()

			if refresh {
				finishedAt := time.Now()
				updateRefreshJob(jobID, func(job *RefreshJob) {
					if progress := findPlatformProgress(job, platformName); progress != nil {
						progress.Status = "success"
						progress.FinishedAt = &finishedAt
						progress.Projects = len(pjs)
						progress.Builds = totalBuilds
						if progress.StartedAt != nil {
							progress.DurationMs = finishedAt.Sub(*progress.StartedAt).Milliseconds()
						}
						appendPlatformLog(progress, fmt.Sprintf("刷新完成：%d 个项目，%d 条构建记录", len(pjs), totalBuilds))
					}
				})
			}
		}()
	}

	wg.Wait()

	if refresh {
		finishedAt := time.Now()
		updateRefreshJob(jobID, func(job *RefreshJob) {
			job.Status = "done"
			job.FinishedAt = &finishedAt
		})
	}

	projects = slices.SortedFunc(slices.Values(projects), func(p1, p2 lib.Project) int {
		return p2.LatestBuild.Timestamp.Compare(p1.LatestBuild.Timestamp)
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ProjectList{
		Projects:     projects,
		LastModified: lastModified,
	})
}
