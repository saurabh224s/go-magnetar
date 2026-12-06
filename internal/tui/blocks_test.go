package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/glamour"
)

func TestShellOutputBlockPreservesNewlines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "multiline output",
			input:    "line1\nline2\nline3",
			contains: "line1\nline2\nline3",
		},
		{
			name:     "output with blank lines",
			input:    "line1\n\nline3",
			contains: "line1\n\nline3",
		},
		{
			name:     "single line",
			input:    "single line",
			contains: "single line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block := shellOutputBlock{text: tt.input}
			md, _ := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"))
			result := block.render(80, md)

			if !strings.Contains(result, tt.contains) {
				t.Errorf("shellOutputBlock.render() = %q, want to contain %q", result, tt.contains)
			}
		})
	}
}

func TestShellCommandBlock(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "simple command",
			input:    "ls -la",
			contains: "ls -la",
		},
		{
			name:     "command with arguments",
			input:    "git commit -m 'test'",
			contains: "git commit -m 'test'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block := shellCommandBlock{text: tt.input}
			result := block.render(80, nil)

			if !strings.Contains(result, tt.contains) {
				t.Errorf("shellCommandBlock.render() = %q, want to contain %q", result, tt.contains)
			}
		})
	}
}

func TestSlashCommandBlock(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "simple command",
			input:    "/help",
			contains: "help",
		},
		{
			name:     "command with arguments",
			input:    "/index file.txt",
			contains: "index file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block := slashCommandBlock{text: tt.input}
			result := block.render(80, nil)

			if !strings.Contains(result, tt.contains) {
				t.Errorf("slashCommandBlock.render() = %q, want to contain %q", result, tt.contains)
			}
		})
	}
}

func TestSplashBlockRender(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		block splashBlock
		want  []string
	}{
		{
			name: "all fields populated",
			block: splashBlock{
				version:   "v1.2.3",
				isStable:  true,
				model:     "gpt-test",
				cwd:       "/workspace/project",
				gitBranch: "feature/splash",
			},
			want: []string{
				"go-magnetar",
				"v1.2.3",
				"Multi-agent TUI: agents, knowledge base, MCP server, codecs and security",
				"Model:",
				"gpt-test",
				"Dir:",
				"/workspace/project",
				"Git:",
				"feature/splash",
				"Type your question and press Enter to send.",
				"Use / for commands, ↑↓ for history, Tab for completion.",
			},
		},
		{
			name: "optional fields omitted",
			block: splashBlock{
				version:  "dev",
				isStable: false,
			},
			want: []string{
				"go-magnetar",
				"dev",
				"Multi-agent TUI: agents, knowledge base, MCP server, codecs and security",
				"Type your question and press Enter to send.",
				"Use / for commands, ↑↓ for history, Tab for completion.",
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.block.render(80, nil)
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("splashBlock.render() = %q, want to contain %q", got, want)
				}
			}

			if tt.name == "optional fields omitted" {
				for _, unwanted := range []string{"Model:", "Dir:", "Git:"} {
					if strings.Contains(got, unwanted) {
						t.Errorf("splashBlock.render() = %q, should not contain %q", got, unwanted)
					}
				}
			}
		})
	}
}

func TestSplashBlockRenderVersionStyle(t *testing.T) {
	t.Parallel()

	const version = "v1.2.3"
	stable := (splashBlock{version: version, isStable: true}).render(80, nil)
	unstable := (splashBlock{version: version, isStable: false}).render(80, nil)

	if want := styOK.Render(" " + version); !strings.Contains(stable, want) {
		t.Errorf("stable splashBlock.render() = %q, want stable version style %q", stable, want)
	}
	if want := styErr.Render(" " + version); !strings.Contains(unstable, want) {
		t.Errorf("unstable splashBlock.render() = %q, want unstable version style %q", unstable, want)
	}
}

func TestSplashBlockRenderWidths(t *testing.T) {
	t.Parallel()

	block := splashBlock{
		version:   "v1.2.3",
		isStable:  true,
		model:     "gpt-test",
		cwd:       "/workspace/project",
		gitBranch: "feature/splash",
	}
	want := block.render(80, nil)

	for _, width := range []int{20, 40, 120} {
		width := width
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			t.Parallel()
			if got := block.render(width, nil); got != want {
				t.Errorf("splashBlock.render(%d) = %q, want %q", width, got, want)
			}
		})
	}
}
