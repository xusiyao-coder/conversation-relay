package main

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/url"
	"strings"
	"time"
)

const extensionID = "hifolbdkffmjelhppmhpmjlpdlploddd"
const hostName = "local.relay.conversations"
const chromeOrigin = "chrome-extension://" + extensionID + "/"

var disconnected = errors.New("Chrome 扩展未连接。请检查连接，或粘贴导入。")
var pages = map[string]string{"gpt": "https://chatgpt.com/", "gemini": "https://gemini.google.com/app"}

func link(dest, body, folder string) string {
	base := "antigravity://open"
	q := url.Values{"prompt": []string{body}}
	if dest == "codex" {
		base = "codex://new"
		if folder != "" {
			q.Set("path", folder)
		}
	} else if dest != "antigravity" {
		return ""
	}
	return base + "?" + strings.ReplaceAll(q.Encode(), "+", "%20")
}
func nonce() string { b := make([]byte, 24); rand.Read(b); return hex.EncodeToString(b) }
func readFrame(r io.Reader) (M, error) {
	var n uint32
	if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
		return nil, err
	}
	if n == 0 || n >= 12*1024*1024 {
		return nil, disconnected
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, err
	}
	var data M
	if json.Unmarshal(b, &data) != nil || data == nil {
		return nil, disconnected
	}
	return data, nil
}
func writeFrame(w io.Writer, v M, max int) error {
	b, err := json.Marshal(v)
	if err != nil || len(b) >= max {
		return errors.New("对话过长，请缩短后重试。")
	}
	if err := binary.Write(w, binary.LittleEndian, uint32(len(b))); err != nil {
		return err
	}
	n, err := w.Write(b)
	if n != len(b) {
		return io.ErrShortWrite
	}
	return err
}
func num(v any) int {
	n, ok := v.(float64)
	if !ok || n < 0 || n > 2147483647 || n != float64(int(n)) {
		return -1
	}
	return int(n)
}
func call(c net.Conn, v M) (M, error) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(19 * time.Second))
	if err := writeFrame(c, v, 12<<20); err != nil {
		return nil, err
	}
	data, err := readFrame(c)
	if err != nil {
		return nil, disconnected
	}
	if msg, ok := data["error"].(string); ok && v["op"] != "draft" {
		return nil, errors.New(msg)
	}
	return data, nil
}

// Only the active desktop user may open a local pipe. The helper translates
// requests one at a time and rejects unexpected replies from an older request.
func serveHost(listener net.Listener, in io.Reader, out io.Writer, show func(int)) {
	done := make(chan struct{})
	defer close(done)
	replies := make(chan M, 8)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			func() {
				defer conn.Close()
				conn.SetDeadline(time.Now().Add(19 * time.Second))
				data, err := readFrame(conn)
				if err != nil {
					return
				}
				switch data["op"] {
				case "tabs", "read", "draft":
				default:
					return
				}
				token := nonce()
				data["token"] = token
				if err = writeFrame(out, data, 1<<20); err != nil {
					writeFrame(conn, M{"error": "草稿过长，请改用粘贴。"}, 12<<20)
					return
				}
				timer := time.NewTimer(16 * time.Second)
				defer timer.Stop()
				for {
					select {
					case r := <-replies:
						if r["token"] == token {
							writeFrame(conn, r, 12<<20)
							return
						}
					case <-done:
						return
					case <-timer.C:
						writeFrame(conn, M{"error": "网页连接超时。"}, 12<<20)
						return
					}
				}
			}()
		}
	}()
	for {
		reply, err := readFrame(in)
		if err != nil {
			return
		}
		if reply["op"] == "show" {
			if t := num(reply["tab"]); t >= 0 {
				go show(t)
			}
			continue
		}
		select {
		case replies <- reply:
		default:
		}
	}
}
