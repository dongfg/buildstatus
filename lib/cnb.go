package lib

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/samber/lo"
	"github.com/tidwall/gjson"
	resty "resty.dev/v3"
)

var CNB_API_PREFIX = "https://api.cnb.cool"

type CNBPlatform struct {
	c *resty.Client
}

func NewCNBPlatform() *CNBPlatform {
	c := resty.New()
	c.SetDebug(os.Getenv("VERBOSE") == "true")
	c.SetHeader("Accept", "application/json")
	c.SetAuthToken(os.Getenv("CNB_TOKEN"))
	return &CNBPlatform{c}
}

func (p *CNBPlatform) Platform() Platform {
	return "CNB"
}

func (p *CNBPlatform) fetchBuilds(repo CNBRepo) ([]Build, error) {
	logs, err := p.getRepoBuildLogs(repo.Path)
	if err != nil || len(logs.Data) == 0 {
		return nil, err
	}
	builds := lo.Map(logs.Data, func(b CNBBuild, _ int) Build {
		t, _ := time.Parse(time.RFC3339, b.CreateTime)
		var status BuildStatus
		switch b.Status { // Build status: "pending", "success", "error", "cancel"
		case "error", "cancel":
			status = Failure
		default:
			status = BuildStatus(b.Status)
		}
		return Build{
			ID:         b.Sn,
			Link:       b.BuildLogURL,
			Platform:   p.Platform(),
			Repository: b.SourceSlug, // 带 org
			Branch:     b.SourceRef,
			Status:     status,
			Timestamp:  t,
			Duration:   int64(b.Duration),
			Commit:     b.CommitTitle,
		}
	})
	return builds, nil
}

func (p *CNBPlatform) FetchProjects() ([]Project, error) {
	return p.FetchProjectsWithProgress(nil)
}

func (p *CNBPlatform) FetchProjectsWithProgress(progress ProgressFunc) ([]Project, error) {
	report := func(message string) {
		if progress != nil {
			progress(message)
		}
	}

	// 查询所有组织
	var groups []string
	report("正在获取组织列表")
	rootGroups, err := p.getAllUserRootGroups()
	if err != nil {
		return nil, err
	}
	for _, rg := range rootGroups {
		groups = append(groups, rg)
		report(fmt.Sprintf("正在获取 %s 的子组织", rg))
		sgs, err := p.getAllUserSubGroups(rg)
		if err != nil {
			return nil, err
		}
		groups = append(groups, sgs...)
	}
	report(fmt.Sprintf("共发现 %d 个组织", len(groups)))
	// 查询所有项目
	var projects []Project
	for _, g := range groups {
		report(fmt.Sprintf("正在获取组织 %s 的仓库", g))
		pjs, err := p.getAllOrgRepos(g)
		if err != nil {
			continue
		}
		for _, pj := range pjs {
			report(fmt.Sprintf("正在拉取 %s 的构建记录", pj.Path))
			builds, err := p.fetchBuilds(pj)
			if err != nil || len(builds) == 0 {
				continue
			}
			projects = append(projects, Project{
				ID:           pj.Path,
				Link:         pj.WebURL,
				Name:         pj.Name,
				Platform:     p.Platform(),
				LatestBuild:  builds[0],
				RecentBuilds: builds,
			})
		}
	}
	return projects, nil
}

func (p *CNBPlatform) httpGET(path string, params map[string]string) (gjson.Result, error) {
	c := p.c
	resp, err := c.R().
		SetQueryParams(params).
		Get(CNB_API_PREFIX + path)
	if err != nil {
		return gjson.Result{}, err
	}
	respBody := resp.String()
	gr := gjson.Parse(respBody)
	if gr.Get("errcode").Int() != 0 {
		return gjson.Result{}, fmt.Errorf("%s", gr.Get("errmsg").String())
	}
	return gr, nil
}

func (p *CNBPlatform) getUserRootGroups(page int, pageSize int) ([]string, error) {
	params := map[string]string{
		"page":      strconv.Itoa(page),
		"page_size": strconv.Itoa(pageSize),
	}
	resp, err := p.httpGET("/user/groups", params)
	if err != nil {
		return nil, err
	}
	return lo.Map(resp.Array(), func(r gjson.Result, _ int) string {
		return r.Get("name").String()
	}), nil
}

func (p *CNBPlatform) getAllUserRootGroups() ([]string, error) {
	return fetchAll(func(page, pageSize int) ([]string, error) {
		return p.getUserRootGroups(page, pageSize)
	})
}

func (p *CNBPlatform) getUserSubGroups(group string, page int, pageSize int) ([]string, error) {
	params := map[string]string{
		"page":      strconv.Itoa(page),
		"page_size": strconv.Itoa(pageSize),
	}
	resp, err := p.httpGET(fmt.Sprintf("/user/groups/%s", group), params)
	if err != nil {
		return nil, err
	}
	groups := lo.Map(resp.Array(), func(r gjson.Result, _ int) string {
		return r.Get("path").String()
	})
	return groups, nil
}

func (p *CNBPlatform) getAllUserSubGroups(group string) ([]string, error) {
	return fetchAll(func(page, pageSize int) ([]string, error) {
		return p.getUserSubGroups(group, page, pageSize)
	})
}

type CNBRepo struct {
	Name   string
	Path   string
	WebURL string
}

func (p *CNBPlatform) getOrgRepos(org string, page int, pageSize int) ([]CNBRepo, error) {
	params := map[string]string{
		"page":       strconv.Itoa(page),
		"page_size":  strconv.Itoa(pageSize),
		"descendant": "sub",
	}
	resp, err := p.httpGET(fmt.Sprintf("/%s/-/repos", org), params)
	if err != nil {
		return nil, err
	}
	groups := lo.Map(resp.Array(), func(r gjson.Result, _ int) CNBRepo {
		return CNBRepo{
			Path:   r.Get("path").String(),
			Name:   r.Get("name").String(),
			WebURL: r.Get("web_url").String(),
		}
	})
	return groups, nil
}

func (p *CNBPlatform) getAllOrgRepos(org string) ([]CNBRepo, error) {
	return fetchAll(func(page, pageSize int) ([]CNBRepo, error) {
		return p.getOrgRepos(org, page, pageSize)
	})
}

type CNBBuild struct {
	BuildLogURL          string `json:"buildLogUrl"`
	CommitTitle          string `json:"commitTitle"`
	CreateTime           string `json:"createTime"`
	Duration             int    `json:"duration"`
	Event                string `json:"event"`
	EventURL             string `json:"eventUrl"`
	Freeze               bool   `json:"freeze"`
	GroupName            string `json:"groupName"`
	Labels               string `json:"labels"`
	NickName             string `json:"nickName"`
	PipelineFailCount    int    `json:"pipelineFailCount"`
	PipelineSuccessCount int    `json:"pipelineSuccessCount"`
	PipelineTotalCount   int    `json:"pipelineTotalCount"`
	Sha                  string `json:"sha"`
	Slug                 string `json:"slug"`
	Sn                   string `json:"sn"`
	SourceRef            string `json:"sourceRef"`
	SourceSlug           string `json:"sourceSlug"`
	Status               string `json:"status"`
	TargetRef            string `json:"targetRef"`
	Title                string `json:"title"`
	UserName             string `json:"userName"`
}

type CNBBuildLogs struct {
	Data      []CNBBuild `json:"data"`
	Init      int        `json:"init,string"` // 1是0否有构建记录
	Timestamp int        `json:"timestamp"`
	Total     int        `json:"total,string"`
}

func (p *CNBPlatform) getRepoBuildLogs(slug string) (CNBBuildLogs, error) {
	now := time.Now()
	oneMonthAgo := now.AddDate(0, -1, 0)
	var logs CNBBuildLogs
	params := map[string]string{
		"page":       "1",
		"pagesize":   "10",
		"event":      "tag_push",
		"createTime": oneMonthAgo.Format("2006-01-02"), // Start date in "YYYY-MM-DD" format, e.g. "2024-12-01"
		"endTime":    now.Format("2006-01-02"),
	}
	resp, err := p.httpGET(fmt.Sprintf("/%s/-/build/logs", slug), params)
	if err != nil {
		return logs, err
	}
	err = json.Unmarshal([]byte(resp.Raw), &logs)
	if err != nil {
		return logs, err
	}
	return logs, nil
}

func fetchAll[T any](fetcher func(page int, pageSize int) ([]T, error)) ([]T, error) {
	pageSize := 10
	page := 1
	var allItems []T

	for {
		items, err := fetcher(page, pageSize)
		if err != nil {
			return allItems, err
		}
		allItems = append(allItems, items...)

		// 如果返回的数量小于每页大小，说明已经是最后一页
		if len(items) < pageSize {
			break
		}
		page++
	}
	return allItems, nil
}
