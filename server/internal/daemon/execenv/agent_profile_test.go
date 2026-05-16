package execenv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaterializeAgentProfileWorkspaceWritesAllowedFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	files := []AgentProfileFileForEnv{
		{FileName: "AGENTS.md", Content: "agent rules"},
		{FileName: "SOUL.md", Content: "identity voice"},
		{FileName: "../escape.md", Content: "bad"},
		{FileName: "nested/TOOLS.md", Content: "bad"},
		{FileName: "README.md", Content: "bad"},
	}

	result, err := MaterializeAgentProfileWorkspace(root, "workspace-1", "agent-1", files)
	if err != nil {
		t.Fatalf("MaterializeAgentProfileWorkspace failed: %v", err)
	}

	wantDir := filepath.Join(root, "workspace-1", "agents", "agent-1", "workspace")
	if result.WorkspaceDir != wantDir {
		t.Fatalf("WorkspaceDir = %q, want %q", result.WorkspaceDir, wantDir)
	}
	if result.Written != 2 {
		t.Fatalf("Written = %d, want 2", result.Written)
	}
	for _, tc := range []struct {
		name string
		want string
	}{
		{name: "AGENTS.md", want: "agent rules"},
		{name: "SOUL.md", want: "identity voice"},
	} {
		data, err := os.ReadFile(filepath.Join(wantDir, tc.name))
		if err != nil {
			t.Fatalf("read %s: %v", tc.name, err)
		}
		if string(data) != tc.want {
			t.Fatalf("%s = %q, want %q", tc.name, string(data), tc.want)
		}
	}
	for _, name := range []string{"escape.md", "nested", "README.md"} {
		if _, err := os.Stat(filepath.Join(wantDir, name)); !os.IsNotExist(err) {
			t.Fatalf("illegal profile file %q should not be materialized", name)
		}
	}
}

func TestMaterializeAgentProfileWorkspaceIsIdempotent(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	first := []AgentProfileFileForEnv{{FileName: "TOOLS.md", Content: "old tools"}}
	second := []AgentProfileFileForEnv{{FileName: "TOOLS.md", Content: "new tools"}}

	result, err := MaterializeAgentProfileWorkspace(root, "workspace-1", "agent-1", first)
	if err != nil {
		t.Fatalf("first materialize failed: %v", err)
	}
	if _, err := MaterializeAgentProfileWorkspace(root, "workspace-1", "agent-1", second); err != nil {
		t.Fatalf("second materialize failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(result.WorkspaceDir, "TOOLS.md"))
	if err != nil {
		t.Fatalf("read TOOLS.md: %v", err)
	}
	if string(data) != "new tools" {
		t.Fatalf("TOOLS.md = %q, want updated content", string(data))
	}
}

func TestInjectAgentProfileIntoTaskWorkDirMergesAgentsFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	profile, err := MaterializeAgentProfileWorkspace(root, "workspace-1", "agent-1", []AgentProfileFileForEnv{
		{FileName: "AGENTS.md", Content: "profile rules"},
		{FileName: "IDENTITY.md", Content: "agent identity"},
	})
	if err != nil {
		t.Fatalf("materialize failed: %v", err)
	}

	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, "AGENTS.md"), []byte("runtime rules\n"), 0o644); err != nil {
		t.Fatalf("seed runtime AGENTS.md: %v", err)
	}

	if err := InjectAgentProfileIntoTaskWorkDir(workDir, profile); err != nil {
		t.Fatalf("InjectAgentProfileIntoTaskWorkDir failed: %v", err)
	}

	agents, err := os.ReadFile(filepath.Join(workDir, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read workdir AGENTS.md: %v", err)
	}
	content := string(agents)
	if !strings.Contains(content, "runtime rules") {
		t.Fatalf("merged AGENTS.md missing runtime rules: %q", content)
	}
	if !strings.Contains(content, "profile rules") {
		t.Fatalf("merged AGENTS.md missing profile rules: %q", content)
	}

	identity, err := os.ReadFile(filepath.Join(workDir, "IDENTITY.md"))
	if err != nil {
		t.Fatalf("read workdir IDENTITY.md: %v", err)
	}
	if string(identity) != "agent identity" {
		t.Fatalf("IDENTITY.md = %q, want profile content", string(identity))
	}
}
