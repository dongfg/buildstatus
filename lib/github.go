package lib

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/go-github/v81/github"
	"github.com/samber/lo"
)

type GithubPlatform struct {
	c *github.Client
}

func NewGithubPlatform() *GithubPlatform {
	c := github.NewClient(nil).WithAuthToken(os.Getenv("GITHUB_TOKEN"))
	return &GithubPlatform{c}
}

func (p *GithubPlatform) Platform() Platform {
	return "Github"
}

func (p *GithubPlatform) fetchBuilds(repo GithubRepo) ([]Build, error) {
	now := time.Now()
	oneMonthAgo := now.AddDate(0, -1, 0)
	ctx := context.Background()
	repoName := strings.TrimPrefix(repo.Path, fmt.Sprintf("%s/", repo.Owner))
	runs, _, err := p.c.Actions.ListRepositoryWorkflowRuns(ctx, repo.Owner, repoName, &github.ListWorkflowRunsOptions{
		Created: ">=" + oneMonthAgo.Format("2006-01-02"),
		ListOptions: github.ListOptions{Page: 1,
			PerPage: 10}})
	if err != nil {
		return nil, err
	}
	builds := lo.Map(runs.WorkflowRuns, func(r *github.WorkflowRun, _ int) Build {
		t := r.CreatedAt.Time
		var status BuildStatus
		switch *r.Status { // Can be one of: completed, action_required, cancelled, failure, neutral, skipped, stale, success, timed_out, in_progress, queued, requested, waiting, pending
		case "cancelled", "failure", "stale", "timed_out":
			status = Failure
		case "completed", "success", "skipped":
			status = Success
		case "queued", "requested", "waiting", "pending", "action_required", "neutral":
			status = Pending
		case "in_progress":
			status = Running
		default:
			status = Pending
		}
		// duration, 有 Get workflow run usage 可以获取，此处简单计算
		startTime := (*r.CreatedAt).Time
		updateTime := (*r.UpdatedAt).Time
		duration := updateTime.Sub(startTime).Milliseconds()
		return Build{
			ID:         strconv.Itoa(int(*r.ID)),
			Link:       *r.HTMLURL,
			Platform:   p.Platform(),
			Repository: *r.Repository.FullName, // 带 org
			Branch:     *r.HeadBranch,
			Status:     status,
			Timestamp:  t,
			Duration:   duration,
			Commit:     *r.HeadCommit.Message,
		}
	})
	return builds, nil
}

func (p *GithubPlatform) FetchProjects() ([]Project, error) {
	return p.FetchProjectsWithProgress(nil)
}

func (p *GithubPlatform) FetchProjectsWithProgress(progress ProgressFunc) ([]Project, error) {
	report := func(message string) {
		if progress != nil {
			progress(message)
		}
	}

	var repos []GithubRepo
	report("正在获取账号仓库列表")
	userRepos, err := p.getAllUserRepos()
	if err != nil {
		return nil, err
	}
	repos = append(repos, userRepos...)
	report("正在获取组织列表")
	orgs, err := p.getAllUserOrgs()
	if err != nil {
		return nil, err
	}
	for _, org := range orgs {
		report(fmt.Sprintf("正在获取组织 %s 的仓库", org))
		rs, err := p.getAllOrgRepos(org)
		if err != nil {
			continue
		}
		repos = append(repos, rs...)
	}
	report(fmt.Sprintf("共发现 %d 个仓库，开始拉取构建记录", len(repos)))
	var projects []Project
	for _, repo := range repos {
		report(fmt.Sprintf("正在拉取 %s 的构建记录", repo.Path))
		builds, err := p.fetchBuilds(repo)
		if err != nil || len(builds) == 0 {
			continue
		}
		projects = append(projects, Project{
			ID:           repo.Path,
			Link:         repo.WebURL,
			Name:         repo.Name,
			Platform:     p.Platform(),
			LatestBuild:  builds[0],
			RecentBuilds: builds,
		})
	}
	return projects, nil
}

func (p *GithubPlatform) getUser() (string, error) {
	ctx := context.Background()
	user, _, err := p.c.Users.Get(ctx, "")
	if err != nil {
		return "", err
	}
	return *user.Login, nil
}

func (p *GithubPlatform) getAllUserOrgs() ([]string, error) {
	ctx := context.Background()
	orgs, _, err := p.c.Organizations.List(ctx, "", &github.ListOptions{PerPage: 100})
	if err != nil {
		return nil, err
	}
	return lo.Map(orgs, func(org *github.Organization, _ int) string {
		return *org.Login
	}), nil
}

type GithubRepo struct {
	Name   string
	Path   string
	WebURL string
	Owner  string
}

func (p *GithubPlatform) getOrgRepos(org string, page int, pageSize int) ([]GithubRepo, error) {
	ctx := context.Background()
	repos, _, err := p.c.Repositories.ListByOrg(ctx, org, &github.RepositoryListByOrgOptions{
		ListOptions: github.ListOptions{Page: page,
			PerPage: pageSize},
	})
	if err != nil {
		return nil, err
	}
	return lo.Map(repos, func(repo *github.Repository, _ int) GithubRepo {
		return GithubRepo{
			Name:   *repo.Name,
			Path:   *repo.FullName,
			WebURL: *repo.URL,
			Owner:  *repo.Owner.Login,
		}
	}), nil
}

func (p *GithubPlatform) getAllOrgRepos(org string) ([]GithubRepo, error) {
	return fetchAll(func(page, pageSize int) ([]GithubRepo, error) {
		return p.getOrgRepos(org, page, pageSize)
	})
}

func (p *GithubPlatform) getUserRepos(page int, pageSize int) ([]GithubRepo, error) {
	ctx := context.Background()
	repos, _, err := p.c.Repositories.ListByAuthenticatedUser(ctx, &github.RepositoryListByAuthenticatedUserOptions{
		ListOptions: github.ListOptions{Page: page,
			PerPage: pageSize},
	})
	if err != nil {
		return nil, err
	}
	return lo.Map(repos, func(repo *github.Repository, _ int) GithubRepo {
		return GithubRepo{
			Name:   *repo.Name,
			Path:   *repo.FullName,
			WebURL: *repo.URL,
		}
	}), nil
}

func (p *GithubPlatform) getAllUserRepos() ([]GithubRepo, error) {
	return fetchAll(func(page, pageSize int) ([]GithubRepo, error) {
		return p.getUserRepos(page, pageSize)
	})
}
