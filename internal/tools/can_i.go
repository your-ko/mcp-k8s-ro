package tools

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/your-ko/mcp-k8s-ro/internal/k8s"
	"github.com/your-ko/mcp-k8s-ro/internal/mcp"
)

type CanI struct {
	client *k8s.Client
}

func NewCanI(client *k8s.Client) CanI {
	return CanI{client: client}
}

func (tool CanI) Name() string {
	return "k8s_can_i"
}

func (tool CanI) Description() string {
	return "Check whether the current kubeconfig user is allowed to perform an action, like 'kubectl auth can-i'. " +
		"Only checks the permission, never performs the action. " +
		"This server is pinned to context '" + tool.client.ContextSummary() + "'. " +
		"Restart the server to switch clusters."
}

func (tool CanI) InputSchema() mcp.InputSchema {
	return mcp.InputSchema{
		Type: "object",
		Properties: json.RawMessage(`{
             "verb":  {"type":"string","description":"Kubernetes API verb, e.g. get, list, watch, create, update, patch, delete, or * for all"},
             "resource":  {"type":"string","description":"Resource type with optional subresource, e.g. pods, deployments, pods/log, pods/exec, or * for all"},
             "name":  {"type":"string","description":"Resource name (omit to check all resources of this type)"},
             "namespace": {"type":"string","description":"Namespace (omit to check across all namespaces or for cluster-scoped resources)"}
         }`),
		Required: []string{"verb", "resource"},
	}
}

func (tool CanI) Execute(params json.RawMessage) (string, error) {
	var p struct {
		Verb      string `json:"verb"`
		Resource  string `json:"resource"`
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	}
	err := json.Unmarshal(params, &p)
	if err != nil {
		return "", err
	}
	if p.Verb == "" || p.Resource == "" {
		return "", errors.New("verb and resource are required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, err := tool.client.CanI(ctx, p.Name, p.Namespace, p.Resource, p.Verb)
	if err != nil {
		return "", &mcp.ToolError{
			Op:  "can't check permissions",
			Err: err,
		}
	}
	return result, nil
}
