package domain

import (
	"fmt"
	"strings"
)

// TransformGitLabEvent превращает payload GitLab в текст сообщения Mattermost.
// Чистая функция — легко тестируется, не зависит от http/логгера/env.
func TransformGitLabEvent(payload map[string]any, eventType string) string {
	project := ExtractProjectName(payload)
	user := ExtractUserName(payload)

	switch ExtractString(payload, "object_kind") {
	case "push":
		ref := ExtractString(payload, "ref")
		total := ExtractNumber(payload, "total_commits_count")
		commits := extractPushCommits(payload)
		msg := fmt.Sprintf("**Push** в `%s`\n", project)
		msg += fmt.Sprintf("Ветка: `%s`, коммитов: %d, автор: %s\n", ref, total, user)
		if commits != "" {
			msg += commits
		}
		return msg

	case "merge_request":
		action := ExtractString(payload, "action")
		title, url := ExtractObjectAttr(payload, "title", "url")
		msg := fmt.Sprintf("**Merge request** (%s) в `%s`\n", action, project)
		msg += fmt.Sprintf("%s\nАвтор: %s\n%s", title, user, url)
		return msg

	case "issue", "work_item":
		action := ExtractString(payload, "action")
		title, url := ExtractObjectAttr(payload, "title", "url")
		msg := fmt.Sprintf("**Issue** (%s) в `%s`\n", action, project)
		msg += fmt.Sprintf("%s\nАвтор: %s\n%s", title, user, url)
		return msg

	case "note":
		note, url := ExtractObjectAttr(payload, "note", "url")
		target := ExtractString(payload, "noteable_type")
		msg := fmt.Sprintf("**Комментарий** (%s) в `%s`\n", target, project)
		msg += fmt.Sprintf("> %s\n%s\n%s", Truncate(note, 300), user, url)
		return msg

	case "pipeline":
		status := ExtractObjectAttrString(payload, "status")
		ref := ExtractObjectAttrString(payload, "ref")
		msg := fmt.Sprintf("**Pipeline** в `%s`\n", project)
		msg += fmt.Sprintf("Статус: `%s`, ветка: `%s`\nАвтор: %s", status, ref, user)
		return msg

	case "job":
		name := ExtractString(payload, "build_name")
		status := ExtractString(payload, "build_status")
		msg := fmt.Sprintf("**Job** в `%s`\n", project)
		msg += fmt.Sprintf("`%s` → `%s`\nАвтор: %s", name, status, user)
		return msg

	case "wiki_page":
		title := ExtractObjectAttrString(payload, "title")
		action := ExtractString(payload, "action")
		msg := fmt.Sprintf("**Wiki** (%s) в `%s`\n", action, project)
		msg += fmt.Sprintf("`%s`", title)
		return msg

	default:
		return fmt.Sprintf("**GitLab event** `%s` в `%s`\nАвтор: %s\nPayload сохранён в логах.",
			eventType, project, user)
	}
}

func extractPushCommits(m map[string]any) string {
	commits, ok := m["commits"].([]any)
	if !ok || len(commits) == 0 {
		return ""
	}
	var sb strings.Builder
	limit := 5
	if len(commits) < limit {
		limit = len(commits)
	}
	for i := 0; i < limit; i++ {
		if c, ok := commits[i].(map[string]any); ok {
			shortID := ""
			if id, ok := c["id"].(string); ok && len(id) >= 8 {
				shortID = id[:8]
			}
			msg, _ := c["message"].(string)
			msg = strings.TrimSpace(strings.Split(msg, "\n")[0])
			sb.WriteString(fmt.Sprintf("- `%s` %s\n", shortID, Truncate(msg, 80)))
		}
	}
	if len(commits) > limit {
		sb.WriteString(fmt.Sprintf("_… и ещё %d коммитов_\n", len(commits)-limit))
	}
	return sb.String()
}
