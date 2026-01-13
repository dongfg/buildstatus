package lib

import "testing"

func TestFetchBuilds(t *testing.T) {
	p := NewGithubPlatform()
	builds, err := p.fetchBuilds(GithubRepo{
		Path:  "dongfg/git-sync",
		Name:  "git-sync",
		Owner: "dongfg",
	})
	if err == nil {
		t.Log(builds)
	} else {
		t.Log(builds)
	}
}
