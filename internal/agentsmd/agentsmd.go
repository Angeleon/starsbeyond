// Package agentsmd renders project context as AGENTS.md-style markdown for
// agents. It is the single source for both the MCP server (cmd/mcp-agent) and
// the HTTP API (internal/handler), which previously carried duplicate builders.
package agentsmd

import (
	"fmt"
	"strings"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// WorkflowMCP is the workflow section for agents driving the MCP tools.
func WorkflowMCP() string {
	var b strings.Builder
	b.WriteString("## Task Workflow (MCP Tools)\n\n")
	b.WriteString("Work is organised as project → feature → story → task; you claim and execute tasks. ")
	b.WriteString("The parent story tracks progress automatically: your first claim moves it to in_progress, ")
	b.WriteString("and completing its last open task marks it done.\n\n")
	b.WriteString("Use these MCP tools (starsbeyond-agent server):\n\n")
	b.WriteString("1. `next_task` — get the highest-priority unclaimed task\n")
	b.WriteString("2. `claim_task` — atomically claim it before starting work; pass the same `session` id for every claim in this conversation\n")
	b.WriteString("3. `progress_task` — append notes as you discover things\n")
	b.WriteString("4. `complete_task` — mark done with a result summary\n")
	b.WriteString("5. `fail_task` — mark failed with an explanation\n")
	b.WriteString("\nEach claim_task response includes only the context you have not seen this session — ")
	b.WriteString("no need to re-fetch project context between tasks. ")
	b.WriteString("Use `list_stories` and `list_tasks` to see how your task fits the bigger picture.\n")
	return b.String()
}

// WorkflowHTTP is the workflow section for agents driving the JSON API.
func WorkflowHTTP(p *model.Project) string {
	ref := p.ID.String()
	if p.Key != nil {
		ref = *p.Key
	}
	var b strings.Builder
	b.WriteString("## Starsbeyond Task API\n\n")
	b.WriteString("Work is organised as project → feature → story → task. Agents claim and execute tasks; ")
	b.WriteString("the parent story tracks progress automatically (first claim moves it to in_progress, ")
	b.WriteString("completing its last open task marks it done). Claim responses include only the context ")
	b.WriteString("your session has not seen yet — send the same \"session\" value with every claim in one conversation.\n\n")
	b.WriteString("```\n")
	fmt.Fprintf(&b, "# Get next available task\nGET /api/tasks/next?project=%s\n\n", ref)
	b.WriteString("# Claim a task (replace <id>, <agent-name>, <session-id>)\n")
	b.WriteString("POST /api/tasks/<id>/claim\n{\"agent\": \"<agent-name>\", \"session\": \"<session-id>\"}\n\n")
	b.WriteString("# Report progress\n")
	b.WriteString("POST /api/tasks/<id>/progress\n{\"note\": \"...\"}\n\n")
	b.WriteString("# Mark done\n")
	b.WriteString("POST /api/tasks/<id>/done\n{\"result\": \"...\"}\n\n")
	b.WriteString("# Mark failed\n")
	b.WriteString("POST /api/tasks/<id>/fail\n{\"error\": \"...\"}\n\n")
	b.WriteString("# Create a new task inside a story\n")
	b.WriteString("POST /api/stories/<story-id>/tasks\n")
	b.WriteString("{\"title\": \"\", \"description\": \"\", \"verify\": \"\", \"acceptance\": \"\", \"priority\": \"medium\"}\n")
	b.WriteString("```\n")
	return b.String()
}

// BuildFull renders the complete AGENTS.md for a project.
func BuildFull(
	p *model.Project,
	globalCtx, projectCtx []model.ContextFile,
	globalSkills, projectSkills []model.Skill,
	workflow string,
) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AGENTS.md — %s\n\n", p.Name)
	writeOverview(&b, p)
	writeContextFiles(&b, "Global Context", globalCtx)
	writeContextFiles(&b, "Project Context", projectCtx)
	writeSkills(&b, "Global Skills", globalSkills)
	writeSkills(&b, "Project Skills", projectSkills)
	b.WriteString(workflow)
	return b.String()
}

// BuildDelta renders only what a session has not yet been sent. On the first
// claim of a session (delta.FullProject) that is the complete AGENTS.md plus
// the story section; afterwards just the new or changed items. Returns "" when
// there is nothing new.
func BuildDelta(delta *store.ContextDelta, workflow string) string {
	if delta.FullProject {
		globalCtx, projectCtx := partitionFiles(delta.ContextFiles)
		globalSkills, projectSkills := partitionSkills(delta.Skills)
		md := BuildFull(delta.Overview, globalCtx, projectCtx, globalSkills, projectSkills, workflow)
		return md + storySection(delta)
	}

	if len(delta.ContextFiles) == 0 && len(delta.Skills) == 0 && delta.Story == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("# Context Update\n\n")
	b.WriteString("Only what is new or changed since your last claim this session; everything else you already have.\n\n")
	globalCtx, projectCtx := partitionFiles(delta.ContextFiles)
	globalSkills, projectSkills := partitionSkills(delta.Skills)
	writeContextFiles(&b, "New/Changed Global Context", globalCtx)
	writeContextFiles(&b, "New/Changed Project Context", projectCtx)
	writeSkills(&b, "New/Changed Global Skills", globalSkills)
	writeSkills(&b, "New/Changed Project Skills", projectSkills)
	b.WriteString(storySection(delta))
	return b.String()
}

func storySection(delta *store.ContextDelta) string {
	if delta.Story == nil {
		return ""
	}
	s := delta.Story
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Your Story: %s\n\n", s.Title)
	if delta.FeatureTitle != "" {
		fmt.Fprintf(&b, "**Feature:** %s\n", delta.FeatureTitle)
	}
	if s.Description != "" {
		fmt.Fprintf(&b, "\n%s\n", s.Description)
	}
	if s.Verify != "" {
		fmt.Fprintf(&b, "\n**Verify:** %s\n", s.Verify)
	}
	if s.Acceptance != "" {
		fmt.Fprintf(&b, "**Acceptance:** %s\n", s.Acceptance)
	}
	return b.String()
}

func writeOverview(b *strings.Builder, p *model.Project) {
	b.WriteString("## Project Overview\n\n")
	fmt.Fprintf(b, "**Name:** %s\n", p.Name)
	if p.Key != nil {
		fmt.Fprintf(b, "**Key:** %s\n", *p.Key)
	}
	if p.Description != "" {
		fmt.Fprintf(b, "**Description:** %s\n", p.Description)
	}
	if p.RepoPath != "" {
		fmt.Fprintf(b, "**Repo:** %s\n", p.RepoPath)
	}
	if len(p.Languages) > 0 {
		fmt.Fprintf(b, "**Languages:** %s\n", strings.Join(p.Languages, ", "))
	}
	b.WriteString("\n")
}

func writeContextFiles(b *strings.Builder, heading string, files []model.ContextFile) {
	if len(files) == 0 {
		return
	}
	fmt.Fprintf(b, "## %s\n\n", heading)
	for _, cf := range files {
		fmt.Fprintf(b, "### %s\n\n%s\n\n", cf.Name, cf.Body)
	}
}

func writeSkills(b *strings.Builder, heading string, skills []model.Skill) {
	if len(skills) == 0 {
		return
	}
	fmt.Fprintf(b, "## %s\n\n", heading)
	for _, sk := range skills {
		fmt.Fprintf(b, "### %s\n\n%s\n\n", sk.Name, sk.Body)
	}
}

func partitionFiles(files []model.ContextFile) (global, project []model.ContextFile) {
	for _, f := range files {
		if f.ProjectID == nil {
			global = append(global, f)
		} else {
			project = append(project, f)
		}
	}
	return
}

func partitionSkills(skills []model.Skill) (global, project []model.Skill) {
	for _, s := range skills {
		if s.ProjectID == nil {
			global = append(global, s)
		} else {
			project = append(project, s)
		}
	}
	return
}
