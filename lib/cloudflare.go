package lib

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/option"
	"github.com/cloudflare/cloudflare-go/v6/pages"
	"github.com/cloudflare/cloudflare-go/v6/workers"
	resty "resty.dev/v3"
)

type CloudflarePlatform struct {
	accountId string
	token     string
	c         *cloudflare.Client
	http      *resty.Client
}

func NewCloudflarePlatform() *CloudflarePlatform {
	token := os.Getenv("CLOUDFLARE_TOKEN")
	c := cloudflare.NewClient(
		option.WithAPIToken(token),
	)
	httpClient := resty.New()
	httpClient.SetTimeout(30 * time.Second)
	httpClient.SetHeader("Accept", "application/json")
	httpClient.SetAuthToken(token)
	return &CloudflarePlatform{
		accountId: os.Getenv("CLOUDFLARE_ACCOUNT"),
		token:     token,
		c:         c,
		http:      httpClient,
	}
}

func (p *CloudflarePlatform) Platform() Platform {
	return "Cloudflare"
}

func (p *CloudflarePlatform) fetchBuilds(name string) ([]Build, error) {
	ctx := context.Background()
	iter := p.c.Pages.Projects.Deployments.ListAutoPaging(ctx, name, pages.ProjectDeploymentListParams{
		AccountID: cloudflare.F(p.accountId),
	})
	var builds []Build
	for iter.Next() {
		d := iter.Current()

		var status = Pending
		switch d.LatestStage.Status {
		case "success":
			status = Success
		case "active":
			status = Running
		case "failure":
			status = Failure
		case "canceled":
			status = Failure
		}

		startTime := d.CreatedOn
		updateTime := d.ModifiedOn
		duration := updateTime.Sub(startTime).Milliseconds()
		builds = append(builds, Build{
			ID:         d.ID,
			Link:       fmt.Sprintf("https://dash.cloudflare.com/%s/pages/view/%s/%s/files", p.accountId, name, d.ID),
			Platform:   p.Platform(),
			Repository: d.Source.Config.RepoName,
			Branch:     d.DeploymentTrigger.Metadata.Branch,
			Status:     status,
			Timestamp:  d.CreatedOn,
			Duration:   duration,
			Commit:     d.DeploymentTrigger.Metadata.CommitMessage,
		})
	}
	return builds, nil
}

type cfWorkerBuildError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cfWorkerBuildsResponse struct {
	Success bool                 `json:"success"`
	Errors  []cfWorkerBuildError `json:"errors"`
	Result  []cfWorkerBuild      `json:"result"`
}

type cfWorkerBuild struct {
	BuildUUID    string  `json:"build_uuid"`
	CreatedOn    *string `json:"created_on"`
	ModifiedOn   *string `json:"modified_on"`
	RunningOn    *string `json:"running_on"`
	StoppedOn    *string `json:"stopped_on"`
	Status       string  `json:"status"`
	BuildOutcome *string `json:"build_outcome"`
	PreviewURL   string  `json:"preview_url"`
	BuildTrigger struct {
		Branch        string `json:"branch"`
		CommitMessage string `json:"commit_message"`
		RepoName      string `json:"repo_name"`
	} `json:"build_trigger_metadata"`
}

func shortBody(body []byte) string {
	text := strings.Join(strings.Fields(string(body)), " ")
	if len(text) > 300 {
		text = text[:300] + "..."
	}
	return text
}

func parseCFTime(value *string) *time.Time {
	if value == nil || *value == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339Nano, *value); err == nil {
		return &t
	}
	if t, err := time.Parse(time.RFC3339, *value); err == nil {
		return &t
	}
	return nil
}

func mapWorkerBuildStatus(build cfWorkerBuild) BuildStatus {
	if build.BuildOutcome != nil {
		switch *build.BuildOutcome {
		case "success":
			return Success
		case "fail", "cancelled", "terminated":
			return Failure
		}
	}
	switch build.Status {
	case "running", "initializing":
		return Running
	default:
		return Pending
	}
}

func workerBuildDuration(build cfWorkerBuild) int64 {
	start := parseCFTime(build.CreatedOn)
	if start == nil {
		return 0
	}
	end := parseCFTime(build.StoppedOn)
	if end == nil {
		end = parseCFTime(build.ModifiedOn)
	}
	if end == nil {
		end = parseCFTime(build.RunningOn)
	}
	if end == nil || end.Before(*start) {
		return 0
	}
	return end.Sub(*start).Milliseconds()
}

func (p *CloudflarePlatform) fetchWorkerBuilds(workerName string, scriptTag string) ([]Build, error) {
	url := fmt.Sprintf(
		"https://api.cloudflare.com/client/v4/accounts/%s/builds/workers/%s/builds",
		p.accountId,
		scriptTag,
	)
	resp, err := p.http.R().
		SetQueryParams(map[string]string{
			"page":     "1",
			"per_page": "10",
		}).
		Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求 Workers 构建接口失败: %w", err)
	}
	body := resp.Bytes()
	if resp.IsError() {
		return nil, fmt.Errorf("Workers 构建接口返回 %d: %s", resp.StatusCode(), shortBody(body))
	}

	var parsed cfWorkerBuildsResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("解析 Workers 构建数据失败: %w; 响应: %s", err, shortBody(body))
	}
	if !parsed.Success {
		details := make([]string, 0, len(parsed.Errors))
		for _, e := range parsed.Errors {
			details = append(details, fmt.Sprintf("%d: %s", e.Code, e.Message))
		}
		if len(details) == 0 {
			return nil, fmt.Errorf("Workers 构建接口返回失败: %s", shortBody(body))
		}
		return nil, fmt.Errorf("Workers 构建接口返回失败: %s", strings.Join(details, "; "))
	}

	var builds []Build
	for _, item := range parsed.Result {
		createdOn := parseCFTime(item.CreatedOn)
		timestamp := time.Time{}
		if createdOn != nil {
			timestamp = *createdOn
		}
		buildID := item.BuildUUID
		if buildID == "" {
			buildID = fmt.Sprintf("%s-%d", workerName, timestamp.Unix())
		}
		link := item.PreviewURL
		if link == "" {
			link = fmt.Sprintf(
				"https://dash.cloudflare.com/%s/workers/services/view/%s/production",
				p.accountId,
				workerName,
			)
		}
		repository := item.BuildTrigger.RepoName
		if repository == "" {
			repository = workerName
		}
		builds = append(builds, Build{
			ID:         buildID,
			Link:       link,
			Platform:   p.Platform(),
			Repository: repository,
			Branch:     item.BuildTrigger.Branch,
			Status:     mapWorkerBuildStatus(item),
			Timestamp:  timestamp,
			Duration:   workerBuildDuration(item),
			Commit:     item.BuildTrigger.CommitMessage,
		})
	}
	slices.SortFunc(builds, func(a, b Build) int {
		return b.Timestamp.Compare(a.Timestamp)
	})
	return builds, nil
}

func (p *CloudflarePlatform) FetchProjects() ([]Project, error) {
	return p.FetchProjectsWithProgress(nil)
}

func (p *CloudflarePlatform) FetchProjectsWithProgress(progress ProgressFunc) ([]Project, error) {
	report := func(message string) {
		if progress != nil {
			progress(message)
		}
	}
	if p.accountId == "" || p.token == "" {
		return nil, fmt.Errorf("CLOUDFLARE_ACCOUNT 或 CLOUDFLARE_TOKEN 未配置")
	}

	ctx := context.Background()
	var projects []Project
	report("正在获取 Pages 项目列表")
	iter := p.c.Pages.Projects.ListAutoPaging(ctx, pages.ProjectListParams{
		AccountID: cloudflare.F(p.accountId),
	})
	if iter.Err() != nil {
		return projects, iter.Err()
	}
	for iter.Next() {
		pj := iter.Current()
		report(fmt.Sprintf("正在拉取项目 %s 的部署记录", pj.Name))
		builds, err := p.fetchBuilds(pj.Name)
		if err != nil || len(builds) == 0 {
			continue
		}
		projects = append(projects, Project{
			ID:           pj.ID,
			Link:         fmt.Sprintf("https://dash.cloudflare.com/%s/pages/view/%s", p.accountId, pj.Name),
			Name:         pj.Name,
			Platform:     p.Platform(),
			LatestBuild:  builds[0],
			RecentBuilds: builds,
		})
	}

	report("正在获取 Workers 脚本列表")
	scripts, err := p.c.Workers.Scripts.List(ctx, workers.ScriptListParams{
		AccountID: cloudflare.F(p.accountId),
	})
	if err != nil {
		report(fmt.Sprintf("获取 Workers 列表失败，跳过 Worker 构建: %v", err))
		return projects, nil
	}
	report(fmt.Sprintf("共发现 %d 个 Worker，开始拉取构建记录", len(scripts.Result)))
	for _, script := range scripts.Result {
		if script.Tag == "" {
			continue
		}
		report(fmt.Sprintf("正在拉取 Worker %s 的构建记录", script.ID))
		builds, err := p.fetchWorkerBuilds(script.ID, script.Tag)
		if err != nil {
			report(fmt.Sprintf("Worker %s 构建记录获取失败: %v", script.ID, err))
			lower := strings.ToLower(err.Error())
			if strings.Contains(lower, "invalid token") || strings.Contains(lower, "返回 401") || strings.Contains(lower, "返回 403") {
				report("Workers 构建接口鉴权失败，跳过剩余 Worker；需要用户级 API Token，并包含 Workers Builds Configuration Edit 与 Workers Scripts Read 权限")
				break
			}
			continue
		}
		if len(builds) == 0 {
			continue
		}
		projects = append(projects, Project{
			ID:           "worker:" + script.Tag,
			Link:         fmt.Sprintf("https://dash.cloudflare.com/%s/workers/services/view/%s/production", p.accountId, script.ID),
			Name:         script.ID,
			Platform:     p.Platform(),
			LatestBuild:  builds[0],
			RecentBuilds: builds,
		})
	}
	return projects, nil
}
