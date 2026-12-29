//go:build e2e

// Package e2e drives the real Kioku binary from outside, as a user would: it
// presses, types and reads what the window shows, over MyGo's automation
// socket.
//
//	go test -tags e2e ./e2e                    # headless
//	KIOKU_E2E_WINDOW=1 go test -tags e2e ./e2e # in a real window
//
// Tests leave screenshots in artifacts/headless/<test>/ or
// artifacts/window/<test>/, which are the evidence that pull requests show.
package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// patience is how long to wait for the app to show what a test expects.
const patience = 8 * time.Second

// inWindow runs the app in a real window rather than on a fake desktop.
var inWindow = os.Getenv("KIOKU_E2E_WINDOW") != ""

var (
	binary    string
	artifacts string
)

func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "kioku-e2e-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	binary = filepath.Join(dir, "kioku")
	build := exec.Command("go", "build", "-tags", "e2e", "-o", binary, "..")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build Kioku: %v\n%s", err, out)
		return 1
	}
	mode := "headless"
	if inWindow {
		mode = "window"
	}
	if artifacts, err = filepath.Abs(filepath.Join("../artifacts", mode)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	os.RemoveAll(artifacts) // screenshots of an earlier run
	return m.Run()
}

// kioku is a running app.
type kioku struct {
	t       *testing.T
	process *exec.Cmd
	conn    net.Conn
	answers *bufio.Reader
	log     *strings.Builder
	shots   string // the folder of this test's screenshots
}

// launch starts the app over the library in dataDir.
func launch(t *testing.T, dataDir string) *kioku {
	t.Helper()
	// Not t.TempDir: a socket's path must be shorter than about 100 bytes.
	socketDir, err := os.MkdirTemp("/tmp", "kioku-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(socketDir) })
	socket := filepath.Join(socketDir, "app.sock")

	k := &kioku{t: t, log: &strings.Builder{}, shots: filepath.Join(artifacts, t.Name())}
	k.process = exec.Command(binary)
	// The tests expect English, whatever this computer prefers.
	k.process.Env = append(os.Environ(), "KIOKU_DATA_DIR="+dataDir, "MYGO_AUTOMATION="+socket, "MYGO_LOCALE=en")
	if !inWindow {
		k.process.Env = append(k.process.Env, "KIOKU_HEADLESS=1")
	}
	k.process.Stdout, k.process.Stderr = k.log, k.log
	if err := k.process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(k.quit)

	k.until("the app to listen", func() error {
		k.conn, err = net.Dial("unix", socket)
		return err
	})
	k.answers = bufio.NewReader(k.conn)
	k.until("the window", func() error {
		_, err := k.call("tree", nil)
		return err
	})
	return k
}

// quit asks the app to quit, which must end it without an error. It may be
// called twice.
func (k *kioku) quit() {
	if k.process == nil {
		return
	}
	if k.conn != nil {
		k.conn.Close()
	}
	k.process.Process.Signal(syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- k.process.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			k.t.Errorf("the app did not end cleanly: %v", err)
		}
	case <-time.After(patience):
		k.process.Process.Kill()
		<-done
		k.t.Error("the app did not quit")
	}
	k.process = nil
	if k.t.Failed() {
		k.t.Logf("the app's log:\n%s", k.log)
	}
}

// until retries fn until it succeeds, or fails the test.
func (k *kioku) until(what string, fn func() error) {
	k.t.Helper()
	deadline := time.Now().Add(patience)
	for {
		err := fn()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			if k.answers != nil {
				k.t.Logf("the window shows:\n%s", strings.Join(k.texts(), "\n"))
			}
			k.t.Fatalf("waited for %s: %v", what, err)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

// call sends one request to the app's automation socket.
func (k *kioku) call(method string, params map[string]any) (json.RawMessage, error) {
	request, err := json.Marshal(map[string]any{"id": 1, "method": method, "params": params})
	if err != nil {
		return nil, err
	}
	k.conn.SetDeadline(time.Now().Add(patience))
	if _, err := k.conn.Write(append(request, '\n')); err != nil {
		return nil, err
	}
	line, err := k.answers.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var answer struct {
		Result json.RawMessage
		Error  *struct{ Code, Message string }
	}
	if err := json.Unmarshal(line, &answer); err != nil {
		return nil, err
	}
	if answer.Error != nil {
		return nil, fmt.Errorf("%s: %s", method, answer.Error.Message)
	}
	return answer.Result, nil
}

// node is an element of the window, as a screen reader sees it.
type node struct {
	ID          string
	Role        string
	Key         any
	Label       string
	Value       string
	Description string
	Placeholder string
	Bounds      struct{ X, Y, Width, Height float64 }
}

func (k *kioku) nodes() []node {
	k.t.Helper()
	result, err := k.call("tree", nil)
	if err != nil {
		k.t.Fatal(err)
	}
	var tree struct{ Nodes []node }
	if err := json.Unmarshal(result, &tree); err != nil {
		k.t.Fatal(err)
	}
	return tree.Nodes
}

func (k *kioku) texts() []string {
	k.t.Helper()
	var out []string
	for _, n := range k.nodes() {
		for _, text := range []string{n.Label, n.Value, n.Description, n.Placeholder} {
			if text != "" {
				out = append(out, text)
			}
		}
	}
	return out
}

func (k *kioku) shows(text string) bool {
	k.t.Helper()
	for _, shown := range k.texts() {
		if strings.Contains(shown, text) {
			return true
		}
	}
	return false
}

// see waits until the window shows each text.
func (k *kioku) see(texts ...string) {
	k.t.Helper()
	for _, text := range texts {
		k.until(fmt.Sprintf("%q to show", text), func() error {
			if !k.shows(text) {
				return fmt.Errorf("it does not")
			}
			return nil
		})
	}
}

// dontSee fails if the window shows text now. Wait with see first.
func (k *kioku) dontSee(text string) {
	k.t.Helper()
	if k.shows(text) {
		k.t.Fatalf("the window shows %q", text)
	}
}

// seeLeave waits until the window no longer shows text, such as a message that
// goes by itself.
func (k *kioku) seeLeave(text string) {
	k.t.Helper()
	k.until(fmt.Sprintf("%q to go", text), func() error {
		if k.shows(text) {
			return fmt.Errorf("it still shows")
		}
		return nil
	})
}

// press clicks the element with a key, once it is there.
func (k *kioku) press(key string) {
	k.t.Helper()
	k.act(key, map[string]any{"action": "press"})
}

// find waits for the element labeled exactly so. If a button and a text say the
// same, it is the button.
func (k *kioku) find(label string) node {
	k.t.Helper()
	var target node
	k.until(fmt.Sprintf("%q to show", label), func() error {
		found := false
		for _, n := range k.nodes() {
			if n.Label == label && (!found || n.Role == "button") {
				target, found = n, true
			}
		}
		if !found {
			return fmt.Errorf("it does not")
		}
		return nil
	})
	return target
}

// click moves the pointer to what is labeled exactly so and clicks there. As
// for a user, the click goes to whatever covers it.
func (k *kioku) click(label string) {
	k.t.Helper()
	b := k.find(label).Bounds
	k.input(map[string]any{"type": "click", "x": b.X + b.Width/2, "y": b.Y + b.Height/2})
}

// apart fails if what is labeled so shares any space with one of the others.
func (k *kioku) apart(label string, others ...string) {
	k.t.Helper()
	a := k.find(label).Bounds
	for _, other := range others {
		b := k.find(other).Bounds
		if a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height {
			k.t.Errorf("%q and %q overlap: %v and %v", label, other, a, b)
		}
	}
}

// fill replaces the text of the field with a key.
func (k *kioku) fill(key, text string) {
	k.t.Helper()
	k.act(key, map[string]any{"action": "setValue", "text": text})
}

func (k *kioku) act(key string, params map[string]any) {
	k.t.Helper()
	params["key"] = key
	k.until("the element "+key, func() error {
		_, err := k.call("act", params)
		return err
	})
	k.settle()
}

// keys presses keys, written as menu accelerators: "Space", "CmdOrCtrl+K".
func (k *kioku) keys(keys ...string) {
	k.t.Helper()
	for _, key := range keys {
		k.input(map[string]any{"type": "key", "key": key})
	}
}

// typeText types into the focused field.
func (k *kioku) typeText(text string) {
	k.t.Helper()
	k.input(map[string]any{"type": "text", "text": text})
}

// write types into the focused field as a user does, key by key: only then
// does the field format Markdown. A new line is the Enter key.
func (k *kioku) write(text string) {
	k.t.Helper()
	var events []map[string]any
	for _, r := range text {
		if r == '\n' {
			events = append(events, map[string]any{"type": "key", "key": "Enter"})
		} else {
			events = append(events, map[string]any{"type": "text", "text": string(r)})
		}
	}
	k.input(events...)
}

// clickAt clicks at a place in the window, whatever is there.
func (k *kioku) clickAt(x, y float64) {
	k.t.Helper()
	k.input(map[string]any{"type": "click", "x": x, "y": y})
}

func (k *kioku) input(events ...map[string]any) {
	k.t.Helper()
	if _, err := k.call("input", map[string]any{"events": events}); err != nil {
		k.t.Fatal(err)
	}
	k.settle()
}

// settle waits until the window has nothing left to draw.
func (k *kioku) settle() {
	k.t.Helper()
	if _, err := k.call("idle", map[string]any{"timeout": 5000}); err != nil {
		k.t.Fatal(err)
	}
}

// menu chooses an item of the menu bar by the labels on the way to it. There is a
// menu bar only with a real window.
func (k *kioku) menu(labels ...string) {
	k.t.Helper()
	if _, err := k.call("menu", map[string]any{"path": labels}); err != nil {
		k.t.Fatal(err)
	}
	k.settle()
}

// windowWidth returns the width of the window's content, in the unit of Bounds.
func (k *kioku) windowWidth() float64 {
	k.t.Helper()
	result, err := k.call("windows", nil)
	if err != nil {
		k.t.Fatal(err)
	}
	var list struct {
		Windows []struct{ ContentBounds struct{ Width float64 } }
	}
	if err := json.Unmarshal(result, &list); err != nil || len(list.Windows) != 1 {
		k.t.Fatalf("want one window: %s, %v", result, err)
	}
	return list.Windows[0].ContentBounds.Width
}

// field returns the field with a key, once it is there.
func (k *kioku) field(key string) node {
	k.t.Helper()
	var field node
	k.until("the field "+key, func() error {
		for _, n := range k.nodes() {
			if n.Key == key {
				field = n
				return nil
			}
		}
		return fmt.Errorf("it is not there")
	})
	return field
}

// reads fails unless the field with a key holds exactly this text. Formatting is
// not part of it, but marks that did not become formatting are.
func (k *kioku) reads(key, text string) {
	k.t.Helper()
	k.until(fmt.Sprintf("%s to read %q", key, text), func() error {
		if got := k.field(key).Value; got != text {
			return fmt.Errorf("it reads %q", got)
		}
		return nil
	})
}

// screenshot saves what the window shows as artifacts/<test>/<name>.png.
func (k *kioku) screenshot(name string) {
	k.t.Helper()
	picture := k.capture()
	if err := os.MkdirAll(k.shots, 0o755); err != nil {
		k.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(k.shots, name+".png"), picture, 0o644); err != nil {
		k.t.Fatal(err)
	}
}

// capture returns what the window shows, as a PNG.
func (k *kioku) capture() []byte {
	k.t.Helper()
	k.settle()
	result, err := k.call("capture", nil)
	if err != nil {
		k.t.Fatal(err)
	}
	var picture struct{ PNG []byte }
	if err := json.Unmarshal(result, &picture); err != nil {
		k.t.Fatal(err)
	}
	return picture.PNG
}
