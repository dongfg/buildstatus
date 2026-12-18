package lib

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	resty "resty.dev/v3"
)

type VercelPlatform struct {
	apiURL string
	c      *resty.Client
}

func NewVercelPlatform() *VercelPlatform {
	c := resty.New()
	c.SetDebug(os.Getenv("VERBOSE") == "true")
	c.SetHeader("Accept", "application/json")
	c.SetTimeout(30 * time.Second)
	return &VercelPlatform{
		apiURL: os.Getenv("VERCEL_PROJECTS_API"),
		c:      c,
	}
}

func (p *VercelPlatform) Platform() Platform {
	return "Vercel"
}
func (p *VercelPlatform) FetchProjects() ([]Project, error) {
	return p.FetchProjectsWithProgress(nil)
}

func (p *VercelPlatform) FetchProjectsWithProgress(progress ProgressFunc) ([]Project, error) {
	report := func(message string) {
		if progress != nil {
			progress(message)
		}
	}
	if strings.TrimSpace(p.apiURL) == "" {
		return nil, fmt.Errorf("VERCEL_PROJECTS_API 未配置")
	}
	report("正在拉取 Vercel 数据")

	var projects []Project
	resp, err := p.c.R().Get(p.apiURL)
	if err != nil {
		return nil, fmt.Errorf("请求 Vercel 数据失败: %w", err)
	}
	body := resp.Bytes()
	if resp.IsError() {
		return nil, fmt.Errorf("Vercel 接口返回 %d: %s", resp.StatusCode(), shortBody(body))
	}
	if err := json.Unmarshal(body, &projects); err != nil {
		var errorBody struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &errorBody) == nil && errorBody.Error != "" {
			return nil, fmt.Errorf("Vercel 接口返回错误: %s", errorBody.Error)
		}
		return nil, fmt.Errorf("解析 Vercel 数据失败: %w; 响应: %s", err, shortBody(body))
	}
	report(fmt.Sprintf("Vercel 数据获取完成，共 %d 个项目", len(projects)))
	return projects, nil
}
