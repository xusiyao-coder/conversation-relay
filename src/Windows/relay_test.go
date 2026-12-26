package main

import (
	"bytes"
	"github.com/ncruces/go-sqlite3/driver"
	"github.com/ncruces/go-sqlite3/ext/fts5"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, path string, sql ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := driver.Open(path, fts5.Register)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range sql {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}
func TestLibraries(t *testing.T) {
	home := filepath.Join(t.TempDir(), "测试 用户 #1")
	l := Library{filepath.Join(home, ".codex"), filepath.Join(home, ".gemini")}
	if list, notes := l.catalog(); len(list)+len(notes) > 0 {
		t.Fatal(list, notes)
	}
	fixture(t, filepath.Join(l.Codex, "state_1.sqlite"), "create table ignored(id)")
	state := filepath.Join(l.Codex, "state_10.sqlite")
	fixture(t, state,
		"create table threads(id,title,name,cwd,rollout_path,source,updated_at,archived)",
		"insert into threads values ('t1','原始标题','新标题','project','','cli',3000,0), ('t2','archived','','','','cli',100,1), ('t3','内部','','','','subagent',101,0)")
	fixture(t, filepath.Join(l.Codex, "thread_history_7.sqlite"),
		"create table thread_items(thread_id,item_type,rollout_ordinal,item_json)",
		"insert into thread_items values('t1','userMessage',1,'{\"type\":\"userMessage\",\"content\":[{\"type\":\"text\",\"text\":\"你好\"}]}'),('t1','agentMessage',2,'{\"type\":\"agentMessage\",\"phase\":\"commentary\",\"text\":\"ignore\"}'),('t1','agentMessage',3,'{\"type\":\"agentMessage\",\"phase\":\"final_answer\",\"text\":\"回答\"}')")
	fixture(t, l.agPath("antigravity"),
		"create table conversation_summaries(conversation_id,title,preview,last_modified_time,workspace_uris,nesting_depth,step_count)",
		"insert into conversation_summaries values ('ag1',null,'另一个对话','2025-04-02 10:00:00','[\"file:///workspace/a\"]',0,3)",
		"create virtual table conversations_fts using fts5(conversation_id,chunk_index,user_step_byte_offsets,user_body,agent_step_byte_offsets,agent_body)",
		"insert into conversations_fts values ('ag1',0,'[[0,0],[2,6]]','内容继续','[[1,0]]','回答')")
	items, notes := l.catalog()
	if len(notes) != 0 || len(items) != 2 || items[0].ID != "ag1" || items[1].Title != "新标题" {
		t.Fatal(items, notes)
	}
	for i, e := range items {
		messages, err := l.read(e)
		if err != nil {
			t.Fatal(err)
		}
		if len(messages) != 3-i || messages[1].Text != "回答" || messages[0].Role != "user" || messages[1].Role != "assistant" {
			t.Fatal(messages)
		}
		if i == 0 && messages[2].Text != "继续" {
			t.Fatal(messages)
		}
	}
	db, err := readDB(state)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE should_not_exist(x)"); err == nil {
		t.Fatal("db writable")
	}
}
func TestFallback(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sessions")
	os.Mkdir(dir, 0700)
	l := Library{root, root}
	e := Entry{Kind: "codex", ID: "abc", Rollout: filepath.Join(dir, "rollout-abc.jsonl")}
	raw := "{\"type\":\"event_msg\",\"payload\":{\"type\":\"user_message\",\"message\":\"开始\"}}\n" +
		"{\"type\":\"event_msg\",\"payload\":{\"type\":\"agent_message\",\"phase\":\"commentary\",\"message\":\"进度\"}}\n" +
		"{\"type\":\"event_msg\",\"payload\":{\"type\":\"item_completed\",\"item\":{\"type\":\"agentMessage\",\"text\":\"结束\"}}}\n"
	os.WriteFile(e.Rollout, []byte(raw), 0600)
	result, err := l.read(e)
	if err != nil || len(result) != 2 || result[0].Text != "开始" || result[1].Text != "结束" {
		t.Fatal(err, result)
	}
	e.Rollout = filepath.Join(root, "rollout-abc.jsonl")
	os.WriteFile(e.Rollout, []byte(raw), 0600)
	if _, err = l.read(e); err == nil {
		t.Fatal("unexpected file")
	}
}
func TestProtocol(t *testing.T) {
	s := "下一步 😃 + & % #\n\n /"
	dir := "C:\\目录\\test + 测试"
	for _, name := range []string{"codex", "antigravity"} {
		u, err := url.Parse(link(name, s, dir))
		if err != nil || u.Scheme != name || u.Query().Get("prompt") != s || strings.Contains(u.RawQuery, "+") || (u.Query().Get("path") == dir) != (name == "codex") {
			t.Fatal(u, err)
		}
	}
	var data bytes.Buffer
	if err := writeFrame(&data, M{"title": s}, 4); err == nil {
		t.Fatal("unbounded frame")
	}
	data.Write([]byte{1, 2, 3, 255})
	if _, err := readFrame(&data); err == nil {
		t.Fatal("malformed data")
	}
}

type fakeListener struct{ conns chan net.Conn }

func (f fakeListener) Accept() (net.Conn, error) {
	c := <-f.conns
	if c == nil {
		return nil, io.EOF
	}
	return c, nil
}
func (f fakeListener) Addr() net.Addr { return nil }
func (f fakeListener) Close() error   { close(f.conns); return nil }
func TestChrome(t *testing.T) {
	l := fakeListener{make(chan net.Conn)}
	defer l.Close()
	helper, chrome := net.Pipe()
	defer chrome.Close()
	pick := make(chan int, 1)
	go serveHost(l, helper, helper, func(tab int) { pick <- tab })
	writeFrame(chrome, M{"op": "show", "tab": 123}, 1<<20)
	select {
	case n := <-pick:
		if n != 123 {
			t.Fatal(n)
		}
	case <-time.After(time.Second):
		t.Fatal("no selection")
	}
	for _, op := range []string{"tabs", "read", "draft"} {
		left, right := net.Pipe()
		l.conns <- left
		got := make(chan M, 1)
		go func() { v, _ := call(right, M{"op": op, "text": "中文 🏃"}); got <- v }()
		msg, err := readFrame(chrome)
		if err != nil || msg["op"] != op || msg["text"] != "中文 🏃" {
			t.Fatal(msg, err)
		}
		writeFrame(chrome, M{"token": "wrong", "error": "stale"}, 1<<20)
		writeFrame(chrome, M{"token": msg["token"], "ok": true}, 1<<20)
		result := <-got
		if result["ok"] != true {
			t.Fatal(result)
		}
	}
}

func TestDrive(t *testing.T) {
	if !strings.HasPrefix(sqliteURI("C:/Users/A #1/.codex/state_5.sqlite"), "file:C:/Users/A%20%231/.codex/state_5.sqlite?mode=ro") {
		t.Fatal("Windows path")
	}
}
