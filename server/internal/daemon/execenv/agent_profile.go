package execenv

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var allowedAgentProfileFiles = map[string]struct{}{
	"AGENTS.md":    {},
	"SOUL.md":      {},
	"TOOLS.md":     {},
	"USER.md":      {},
	"IDENTITY.md":  {},
	"HEARTBEAT.md": {},
}

var orderedAgentProfileFiles = []string{
	"AGENTS.md",
	"SOUL.md",
	"TOOLS.md",
	"USER.md",
	"IDENTITY.md",
	"HEARTBEAT.md",
}

// AgentProfileWorkspace is the daemon-local materialized view of an agent profile.
type AgentProfileWorkspace struct {
	WorkspaceDir string
	FileNames    []string
	Written      int
	Skipped      int
}

// MaterializeAgentProfileWorkspace writes profile files to the agent's
// persistent workspace:
//
//	{workspacesRoot}/{workspaceID}/agents/{agentID}/workspace
func MaterializeAgentProfileWorkspace(workspacesRoot, workspaceID, agentID string, files []AgentProfileFileForEnv) (*AgentProfileWorkspace, error) {
	if workspacesRoot == "" {
		return nil, fmt.Errorf("agent profile: workspaces root is required")
	}
	if !isSafePathElement(workspaceID) {
		return nil, fmt.Errorf("agent profile: invalid workspace ID")
	}
	if !isSafePathElement(agentID) {
		return nil, fmt.Errorf("agent profile: invalid agent ID")
	}

	workspaceDir := AgentProfileWorkspaceDir(workspacesRoot, workspaceID, agentID)
	if err := os.MkdirAll(workspaceDir, 0o755); err != nil {
		return nil, fmt.Errorf("agent profile: create workspace dir: %w", err)
	}

	result := &AgentProfileWorkspace{WorkspaceDir: workspaceDir}
	seen := make(map[string]struct{}, len(files))
	for _, file := range files {
		name := strings.TrimSpace(file.FileName)
		if !isAllowedAgentProfileFile(name) {
			result.Skipped++
			continue
		}
		seen[name] = struct{}{}
		if err := os.WriteFile(filepath.Join(workspaceDir, name), []byte(file.Content), 0o644); err != nil {
			return nil, fmt.Errorf("agent profile: write %s: %w", name, err)
		}
		result.FileNames = append(result.FileNames, name)
		result.Written++
	}

	if len(files) > 0 {
		for name := range allowedAgentProfileFiles {
			if _, ok := seen[name]; ok {
				continue
			}
			if err := os.Remove(filepath.Join(workspaceDir, name)); err != nil && !os.IsNotExist(err) {
				return nil, fmt.Errorf("agent profile: remove stale %s: %w", name, err)
			}
		}
	}

	return result, nil
}

// AgentProfileWorkspaceDir returns the daemon-local persistent workspace path
// for an agent profile without touching the filesystem.
func AgentProfileWorkspaceDir(workspacesRoot, workspaceID, agentID string) string {
	return filepath.Join(workspacesRoot, workspaceID, "agents", agentID, "workspace")
}

// InjectAgentProfileIntoTaskWorkDir copies materialized profile files into the
// per-task workdir. AGENTS.md is merged with any provider runtime AGENTS.md so
// the Multica runtime contract remains visible.
func InjectAgentProfileIntoTaskWorkDir(workDir string, profile *AgentProfileWorkspace) error {
	if workDir == "" || profile == nil || profile.WorkspaceDir == "" {
		return nil
	}
	for _, name := range profile.FileNames {
		if !isAllowedAgentProfileFile(name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(profile.WorkspaceDir, name))
		if err != nil {
			return fmt.Errorf("agent profile: read materialized %s: %w", name, err)
		}
		target := filepath.Join(workDir, name)
		if name == "AGENTS.md" {
			if err := mergeProfileAgentsFile(target, string(data)); err != nil {
				return err
			}
			continue
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("agent profile: inject %s: %w", name, err)
		}
	}
	return nil
}

// RenderAgentProfileForPrompt renders profile files as inline prompt context
// for providers that do not read bootstrap files from the task workdir.
func RenderAgentProfileForPrompt(profile *AgentProfileWorkspace) string {
	if profile == nil || profile.WorkspaceDir == "" {
		return ""
	}
	var b strings.Builder
	for _, name := range orderedAgentProfileFiles {
		if !containsProfileFile(profile.FileNames, name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(profile.WorkspaceDir, name))
		if err != nil {
			continue
		}
		content := strings.TrimSpace(string(data))
		if content == "" {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("# Agent Profile Files\n\n")
		} else {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "## %s\n\n%s\n", name, content)
	}
	return strings.TrimSpace(b.String())
}

const (
	profileAgentsBegin = "<!-- MULTICA_AGENT_PROFILE_AGENTS_BEGIN -->"
	profileAgentsEnd   = "<!-- MULTICA_AGENT_PROFILE_AGENTS_END -->"
)

func mergeProfileAgentsFile(path, profileContent string) error {
	existingBytes, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("agent profile: read existing AGENTS.md: %w", err)
	}
	existing := string(existingBytes)
	existing = stripProfileAgentsBlock(existing)

	var b strings.Builder
	b.WriteString(strings.TrimRight(existing, "\n"))
	if b.Len() > 0 {
		b.WriteString("\n\n")
	}
	b.WriteString(profileAgentsBegin)
	b.WriteString("\n# Agent Profile: AGENTS.md\n\n")
	b.WriteString(strings.TrimRight(profileContent, "\n"))
	b.WriteString("\n")
	b.WriteString(profileAgentsEnd)
	b.WriteString("\n")

	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("agent profile: inject AGENTS.md: %w", err)
	}
	return nil
}

func stripProfileAgentsBlock(content string) string {
	start := strings.Index(content, profileAgentsBegin)
	if start < 0 {
		return content
	}
	end := strings.Index(content[start:], profileAgentsEnd)
	if end < 0 {
		return content[:start]
	}
	end += start + len(profileAgentsEnd)
	return strings.TrimRight(content[:start]+content[end:], "\n")
}

func isAllowedAgentProfileFile(name string) bool {
	if name == "" || filepath.Base(name) != name {
		return false
	}
	_, ok := allowedAgentProfileFiles[name]
	return ok
}

func isSafePathElement(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || value == "." || value == ".." {
		return false
	}
	return filepath.Base(value) == value
}

func containsProfileFile(names []string, want string) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}
