package lib

import (
	"context"
	"fmt"
	"os"

	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/option"
	"github.com/cloudflare/cloudflare-go/v6/pages"
)

type CloudflarePlatform struct {
	accountId string
	c         *cloudflare.Client
}

func NewCloudflarePlatform() *CloudflarePlatform {
	token := os.Getenv("CLOUDFLARE_TOKEN")
	c := cloudflare.NewClient(
		option.WithAPIToken(token),
	)
	return &CloudflarePlatform{
		accountId: os.Getenv("CLOUDFLARE_ACCOUNT"),
		c:         c,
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

func (p *CloudflarePlatform) FetchProjects() ([]Project, error) {
	return p.FetchProjectsWithProgress(nil)
}

func (p *CloudflarePlatform) FetchProjectsWithProgress(progress ProgressFunc) ([]Project, error) {
	report := func(message string) {
		if progress != nil {
			progress(message)
		}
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
	return projects, nil
}
