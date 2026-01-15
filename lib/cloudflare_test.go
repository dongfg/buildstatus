package lib

import "testing"

func TestCfFetchProjects(t *testing.T) {
	p := NewCloudflarePlatform()
	projects, err := p.FetchProjects()
	if err == nil {
		t.Log(projects)
	} else {
		t.Log(projects)
	}
}
