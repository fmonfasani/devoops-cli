package api

import (
	"encoding/json"
	"fmt"

	"github.com/go-resty/resty/v2"
)

type Client struct {
	baseURL  string
	token    string
	http     *resty.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		http:    resty.New().SetAuthToken(token).SetHeader("Content-Type", "application/json"),
	}
}

type DeployResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func (c *Client) Deploy(applicationUUID string) (*DeployResult, error) {
	resp, err := c.http.R().
		SetBody(map[string]string{"application_uuid": applicationUUID}).
		Post(c.url("/api/v1/deploy"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var result DeployResult
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return &result, nil
}

type RollbackResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func (c *Client) Rollback(deploymentUUID string) (*RollbackResult, error) {
	resp, err := c.http.R().
		SetBody(map[string]string{"deployment_uuid": deploymentUUID}).
		Post(c.url("/api/v1/deployments/rollback"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var result RollbackResult
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return &result, nil
}

func (c *Client) Logs(applicationUUID string) ([]string, error) {
	resp, err := c.http.R().
		SetQueryParam("application_uuid", applicationUUID).
		Get(c.url("/api/v1/deployments/logs"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var lines []string
	if err := json.Unmarshal(resp.Body(), &lines); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return lines, nil
}

type AutomationResult struct {
	ID string `json:"id"`
}

func (c *Client) RunAutomation(hookID string) (*AutomationResult, error) {
	resp, err := c.http.R().
		SetBody(map[string]string{"hook_id": hookID}).
		Post(c.url("/api/v1/automations/run"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var result AutomationResult
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return &result, nil
}

type Hook struct {
	ID     string `json:"id"`
	Event  string `json:"event"`
	URL    string `json:"url"`
	Status string `json:"is_active"`
}

func (c *Client) ListAutomationHooks() ([]Hook, error) {
	resp, err := c.http.R().Get(c.url("/api/v1/automation-hooks"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var hooks []Hook
	if err := json.Unmarshal(resp.Body(), &hooks); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return hooks, nil
}

type EnvVar struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (c *Client) CreateEnv(applicationUUID, key, value string) (*EnvVar, error) {
	resp, err := c.http.R().
		SetBody(map[string]string{
			"application_uuid": applicationUUID,
			"key":              key,
			"value":            value,
		}).
		Post(c.url("/api/v1/environments"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var env EnvVar
	if err := json.Unmarshal(resp.Body(), &env); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return &env, nil
}

func (c *Client) ListEnvs(applicationUUID string) ([]EnvVar, error) {
	resp, err := c.http.R().
		SetQueryParam("application_uuid", applicationUUID).
		Get(c.url("/api/v1/environments"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var vars []EnvVar
	if err := json.Unmarshal(resp.Body(), &vars); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return vars, nil
}

func (c *Client) DeleteEnv(envID string) error {
	resp, err := c.http.R().Delete(c.url("/api/v1/environments/" + envID))

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return fmt.Errorf("API error: %s", resp.String())
	}

	return nil
}

type AgentResult struct {
	Output string `json:"output"`
}

func (c *Client) AgentExecute(agentName, command string) (*AgentResult, error) {
	resp, err := c.http.R().
		SetBody(map[string]string{
			"agent":   agentName,
			"command": command,
		}).
		Post(c.url("/api/v1/agents/execute"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var result AgentResult
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return &result, nil
}

type AgentStatus struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	State  string `json:"state"`
	Uptime string `json:"uptime"`
}

func (c *Client) AgentStatus(agentName string) (*AgentStatus, error) {
	resp, err := c.http.R().
		SetQueryParam("name", agentName).
		Get(c.url("/api/v1/agents/status"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var status AgentStatus
	if err := json.Unmarshal(resp.Body(), &status); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return &status, nil
}

func (c *Client) ListAgents() ([]AgentStatus, error) {
	resp, err := c.http.R().Get(c.url("/api/v1/agents"))

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}

	var agents []AgentStatus
	if err := json.Unmarshal(resp.Body(), &agents); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return agents, nil
}

func (c *Client) url(path string) string {
	return c.baseURL + path
}
