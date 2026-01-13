package lib

type GithubPlatform struct{}

func NewGithubPlatform() *GithubPlatform {
	return &GithubPlatform{}
}

func (p *GithubPlatform) Platform() Platform {
	return "Github"
}

func (p *GithubPlatform) fetchBuilds(id, name string) ([]Build, error) {
	return nil, nil
}

func (p *GithubPlatform) FetchProjects() ([]Project, error) {
	return nil, nil
}
