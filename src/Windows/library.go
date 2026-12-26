package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ncruces/go-sqlite3/driver"
	"github.com/ncruces/go-sqlite3/ext/fts5"
)

type M = map[string]any
type Entry struct {
	Kind, ID, Title, Folder, Rollout string
	Time                             int64
}

func (e Entry) key() string { return e.Kind + "/" + e.ID }
func (e Entry) view() M {
	source := "antigravity"
	if e.Kind == "codex" {
		source = "codex"
	}
	return M{"source": source, "id": e.key(), "title": e.Title, "folder": e.Folder, "time": e.Time * 1000, "cli": e.Kind == "antigravity-cli"}
}

type Library struct{ Codex, Gemini string }

func latest(root, prefix string) string {
	list, _ := os.ReadDir(root)
	best := -1
	file := ""
	for _, f := range list {
		n := f.Name()
		if f.IsDir() || !strings.HasPrefix(n, prefix+"_") || !strings.HasSuffix(n, ".sqlite") {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(n, prefix+"_"), ".sqlite"))
		if err == nil && v > best {
			best = v
			file = filepath.Join(root, n)
		}
	}
	return file
}

// Keep a Windows drive letter at the start of the path passed to Go's VFS.
func sqliteURI(path string) string {
	u := url.URL{Path: path}
	return "file:" + u.EscapedPath() + "?mode=ro&_pragma=busy_timeout(900)&_pragma=query_only(1)"
}
func readDB(path string) (*sql.DB, error) {
	s, err := os.Stat(path)
	if err != nil || !s.Mode().IsRegular() {
		return nil, errors.New("未找到本机索引，可复制对话后导入。")
	}
	uri := sqliteURI(filepath.ToSlash(path))
	db, err := driver.Open(uri, fts5.Register)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = db.Ping(); err != nil {
		db.Close()
		return nil, errors.New("暂时无法读取本机索引。")
	}
	return db, nil
}
func folder(s string) string {
	if s == "" {
		return ""
	}
	return filepath.Base(filepath.Clean(s))
}
func (l Library) codexList() ([]Entry, error) {
	db, err := readDB(latest(l.Codex, "state"))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var hasName int
	if err = db.QueryRow("SELECT count(*) FROM pragma_table_info('threads') WHERE name='name'").Scan(&hasName); err != nil {
		return nil, err
	}
	title := "title"
	if hasName > 0 {
		title = "coalesce(nullif(trim(name),''),title)"
	}
	rows, err := db.Query("SELECT id,substr(coalesce(" + title + ",''),1,130),updated_at,coalesce(cwd,''),coalesce(rollout_path,'') FROM threads WHERE archived=0 AND source NOT LIKE '%subagent%' AND source!='review' ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		e := Entry{Kind: "codex"}
		var path string
		if err = rows.Scan(&e.ID, &e.Title, &e.Time, &path, &e.Rollout); err != nil {
			return out, err
		}
		e.Folder = folder(path)
		if strings.TrimSpace(e.Title) == "" {
			e.Title = "Codex 对话"
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
func (l Library) agPath(kind string) string {
	return filepath.Join(l.Gemini, kind, "conversation_summaries.db")
}
func (l Library) agList(kind string) ([]Entry, error) {
	db, err := readDB(l.agPath(kind))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT conversation_id,substr(coalesce(nullif(trim(title),''),preview,''),1,130),coalesce(strftime('%s',last_modified_time),0),coalesce(workspace_uris,'[]') FROM conversation_summaries WHERE nesting_depth=0 AND step_count>0 ORDER BY last_modified_time DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		e := Entry{Kind: kind}
		var paths string
		if err = rows.Scan(&e.ID, &e.Title, &e.Time, &paths); err != nil {
			return out, err
		}
		if e.ID == "" || filepath.Base(e.ID) != e.ID || strings.ContainsAny(e.ID, "/\\:") {
			continue
		}
		if kind == "antigravity-cli" {
			if _, err := os.Stat(filepath.Join(l.Gemini, kind, "conversations", e.ID+".db")); err != nil {
				continue
			}
		}
		if e.Title == "" {
			e.Title = "Antigravity 对话"
		}
		var dirs []string
		if json.Unmarshal([]byte(paths), &dirs) == nil && len(dirs) > 0 {
			if u, err := url.Parse(dirs[0]); err == nil && u.Scheme == "file" {
				e.Folder = folder(u.Path)
			}
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
func (l Library) catalog() ([]Entry, []string) {
	all := []Entry{}
	notes := []string{}
	if latest(l.Codex, "state") != "" {
		list, err := l.codexList()
		if err != nil {
			notes = append(notes, "Codex 索引不可用，请刷新或手动导入。")
		} else {
			all = append(all, list...)
		}
	}
	seen := map[string]bool{}
	for _, kind := range []string{"antigravity", "antigravity-cli"} {
		if _, err := os.Stat(l.agPath(kind)); err != nil {
			continue
		}
		list, err := l.agList(kind)
		if err != nil {
			notes = append(notes, "Antigravity 索引不可用，请刷新或手动导入。")
			continue
		}
		for _, e := range list {
			if !seen[e.ID] {
				seen[e.ID] = true
				all = append(all, e)
			}
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Time > all[j].Time })
	return all, notes
}

type Message struct {
	Role string `json:"role"`
	Text string `json:"text"`
}
type item struct {
	Type, Phase, Text, Message string
	Content                    []struct{ Type, Text string }
}

func addCodex(out []Message, p item) []Message {
	role := "user"
	switch strings.ToLower(p.Type) {
	case "agentmessage", "agent_message":
		if p.Phase != "" && p.Phase != "final_answer" && p.Phase != "finalAnswer" {
			return out
		}
		role = "assistant"
	case "usermessage", "user_message":
	default:
		return out
	}
	body := p.Text
	if body == "" {
		body = p.Message
	}
	if body == "" {
		parts := []string{}
		for _, part := range p.Content {
			switch part.Type {
			case "text", "input_text", "output_text":
				parts = append(parts, part.Text)
			case "localImage", "local_image", "image":
				parts = append(parts, "[图片未随对话转移]")
			}
		}
		body = strings.Join(parts, "\n")
	}
	body = strings.TrimSpace(body)
	if strings.HasPrefix(body, "<send_user_message_question_reply>") {
		body = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(body, "<send_user_message_question_reply>"), "</send_user_message_question_reply>"))
	}
	if body != "" {
		return append(out, Message{role, body})
	}
	return out
}
func (l Library) history(id string) ([]Message, error) {
	db, err := readDB(latest(l.Codex, "thread_history"))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT item_json FROM thread_items WHERE thread_id=? AND item_type IN ('userMessage','agentMessage') ORDER BY rollout_ordinal", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var raw []byte
		var data item
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if json.Unmarshal(raw, &data) == nil {
			out = addCodex(out, data)
		}
	}
	return out, rows.Err()
}
func (l Library) rollout(e Entry) ([]Message, error) {
	bad := errors.New("无法定位本机对话文件，请在 Codex 打开后重试。")
	if !filepath.IsAbs(e.Rollout) || !strings.HasSuffix(e.Rollout, e.ID+".jsonl") {
		return nil, bad
	}
	root, err := filepath.EvalSymlinks(filepath.Join(l.Codex, "sessions"))
	if err != nil {
		return nil, bad
	}
	path, err := filepath.EvalSymlinks(e.Rollout)
	if err != nil {
		return nil, bad
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) || !strings.HasSuffix(path, e.ID+".jsonl") {
		return nil, bad
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, bad
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 65536), 16000000)
	var out []Message
	for sc.Scan() {
		var line struct {
			Type    string
			Payload struct {
				item
				Item item
			}
		}
		if json.Unmarshal(sc.Bytes(), &line) != nil || line.Type != "event_msg" {
			continue
		}
		switch line.Payload.Type {
		case "item_completed":
			out = addCodex(out, line.Payload.Item)
		case "user_message", "agent_message":
			out = addCodex(out, line.Payload.item)
		}
	}
	return out, sc.Err()
}
func (l Library) agRead(e Entry) ([]Message, error) {
	db, err := readDB(l.agPath(e.Kind))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT user_step_byte_offsets,user_body,agent_step_byte_offsets,agent_body FROM conversations_fts WHERE conversation_id=? AND chunk_index>=0 ORDER BY chunk_index", e.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type part struct {
		index int
		m     Message
	}
	var parts []part
	for rows.Next() {
		var r [4]sql.NullString
		if err = rows.Scan(&r[0], &r[1], &r[2], &r[3]); err != nil {
			return nil, err
		}
		for i, role := range []string{"user", "assistant"} {
			body := r[2*i+1].String
			if strings.TrimSpace(body) == "" {
				continue
			}
			var offsets [][]int
			invalid := errors.New("索引格式有变化")
			if json.Unmarshal([]byte(r[2*i].String), &offsets) != nil || len(offsets) == 0 {
				return nil, invalid
			}
			for _, pair := range offsets {
				if len(pair) != 2 {
					return nil, invalid
				}
			}
			for n, pair := range offsets {
				end := len(body)
				if n+1 < len(offsets) {
					end = offsets[n+1][1]
				}
				if pair[1] < 0 || pair[1] > end || end > len(body) || !utf8.ValidString(body[pair[1]:end]) {
					return nil, invalid
				}
				if s := strings.TrimSpace(body[pair[1]:end]); s != "" {
					parts = append(parts, part{pair[0], Message{role, s}})
				}
			}
		}
	}
	sort.SliceStable(parts, func(i, j int) bool { return parts[i].index < parts[j].index })
	var out []Message
	for _, p := range parts {
		out = append(out, p.m)
	}
	return out, rows.Err()
}
func (l Library) read(e Entry) ([]Message, error) {
	var out []Message
	var err error
	switch e.Kind {
	case "codex":
		out, err = l.history(e.ID)
		if err != nil || len(out) == 0 {
			out, err = l.rollout(e)
		}
	case "antigravity", "antigravity-cli":
		out, err = l.agRead(e)
	}
	if err != nil || len(out) == 0 {
		return nil, errors.New("暂无可读取的文字消息。请刷新，或复制对话后按 Ctrl+V。")
	}
	return out, nil
}
