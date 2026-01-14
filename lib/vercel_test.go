package lib

import "testing"

func TestFetchProjects(t *testing.T) {
	p := NewVercelPlatform()
	projects, err := p.FetchProjects()
	if err == nil {
		t.Log(projects)
	} else {
		t.Log(projects)
	}
}
