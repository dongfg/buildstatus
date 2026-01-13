package lib

import (
	"testing"
)

func TestGetUserRootGroups(t *testing.T) {
	p := NewCNBPlatform()
	logs, err := p.getRepoBuildLogs("kuaiche100/coding-backup/iac-kuaiche-app")
	if err == nil {
		t.Log(logs)
	} else {
		t.Log(err)
	}
}

func TestGetAllOrgRepos(t *testing.T) {
	p := NewCNBPlatform()
	repos, err := p.getAllOrgRepos("kuaiche100")
	if err == nil {
		t.Log(repos)
	} else {
		t.Log(err)
	}
}
