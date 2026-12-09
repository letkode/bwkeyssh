// Command fakebw imitates the parts of the bw CLI that this project uses, keeping
// its state in the JSON file named by FAKEBW_STATE. It exists only for tests.
//
// Failure injection: FAKEBW_FAIL="sync:2,create:1" makes the first 2 calls of
// "sync" and the first call of "create" fail with a network error.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type state struct {
	LoggedIn  bool             `json:"loggedIn"`
	Password  string           `json:"password"`
	Session   string           `json:"session"`
	Items     []map[string]any `json:"items"`  // local copy, what "list items" shows
	Remote    []map[string]any `json:"remote"` // on the server; reaches Items on sync
	Orgs      []map[string]any `json:"orgs"`
	Colls     []map[string]any `json:"collections"`
	Calls     map[string]int   `json:"calls"`
	Log       []logEntry       `json:"log"`
	NextID    int              `json:"nextId"`
	LockedOut bool             `json:"lockedOut"`
}

type logEntry struct {
	Args       []string `json:"args"`
	HasSession bool     `json:"hasSession"`
	Session    string   `json:"session"`
	NodeOpts   string   `json:"nodeOptions"`
	StdinBytes int      `json:"stdinBytes"`
}

var path = os.Getenv("FAKEBW_STATE")

func load() *state {
	data, err := os.ReadFile(path)
	if err != nil {
		fail("fakebw: cannot read state: " + err.Error())
	}
	var s state
	if err := json.Unmarshal(data, &s); err != nil {
		fail("fakebw: bad state: " + err.Error())
	}
	if s.Calls == nil {
		s.Calls = map[string]int{}
	}
	return &s
}

func (s *state) save() {
	data, _ := json.MarshalIndent(s, "", " ")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		fail("fakebw: cannot write state: " + err.Error())
	}
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

// injected reports whether this call of cmd must fail, counting calls.
func (s *state) injected(cmd string) bool {
	s.Calls[cmd]++
	for _, spec := range strings.Split(os.Getenv("FAKEBW_FAIL"), ",") {
		name, n, ok := strings.Cut(spec, ":")
		if !ok || name != cmd {
			continue
		}
		if limit, err := strconv.Atoi(n); err == nil && s.Calls[cmd] <= limit {
			return true
		}
	}
	return false
}

func (s *state) unlocked() bool {
	return s.LoggedIn && os.Getenv("BW_SESSION") != "" && os.Getenv("BW_SESSION") == s.Session
}

func (s *state) requireUnlocked() {
	if !s.LoggedIn {
		s.save()
		fail("You are not logged in.")
	}
	if !s.unlocked() {
		s.save()
		fail("Vault is locked.")
	}
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(v)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("fakebw: no command")
	}
	s := load()
	var stdin []byte
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
		stdin, _ = io.ReadAll(os.Stdin)
	}
	s.Log = append(s.Log, logEntry{
		Args: args, HasSession: os.Getenv("BW_SESSION") != "", Session: os.Getenv("BW_SESSION"),
		NodeOpts: os.Getenv("NODE_OPTIONS"), StdinBytes: len(stdin),
	})

	switch args[0] {
	case "status":
		status := "unauthenticated"
		if s.LoggedIn {
			status = "locked"
			if s.unlocked() {
				status = "unlocked"
			}
		}
		s.save()
		printJSON(map[string]any{"status": status})

	case "unlock":
		if !s.LoggedIn {
			s.save()
			fail("You are not logged in.")
		}
		envName := ""
		for i, a := range args {
			if a == "--passwordenv" && i+1 < len(args) {
				envName = args[i+1]
			}
			if strings.HasPrefix(a, "--password") && a != "--passwordenv" && a != "--passwordfile" {
				fail("fakebw: password must not be an argument")
			}
		}
		if envName == "" || os.Getenv(envName) != s.Password {
			s.save()
			fail("Invalid master password.")
		}
		s.save()
		fmt.Print(s.Session)

	case "sync":
		if s.injected("sync") {
			s.save()
			fail("FetchError: request to https://api.bitwarden.com failed, reason: connect ETIMEDOUT")
		}
		s.requireUnlocked()
		s.Items = append(s.Items, s.Remote...)
		s.Remote = nil
		s.save()
		fmt.Println("Syncing complete.")

	case "list":
		s.requireUnlocked()
		s.save()
		switch args[1] {
		case "items":
			printJSON(s.Items)
		case "organizations":
			printJSON(s.Orgs)
		case "org-collections":
			org := ""
			for i, a := range args {
				if a == "--organizationid" && i+1 < len(args) {
					org = args[i+1]
				}
			}
			var out []map[string]any
			for _, c := range s.Colls {
				if c["organizationId"] == org {
					out = append(out, c)
				}
			}
			printJSON(out)
		default:
			fail("fakebw: unknown list " + args[1])
		}

	case "get":
		s.requireUnlocked()
		s.save()
		switch args[1] {
		case "item":
			for _, it := range s.Items {
				if it["id"] == args[2] {
					printJSON(it)
					return
				}
			}
			fail("Not found.")
		case "template":
			printJSON(map[string]any{
				"organizationId": nil, "collectionIds": nil, "folderId": nil, "type": 1, "name": "Item name",
				"notes": "Some notes about this item.", "favorite": false, "fields": []any{}, "reprompt": 0,
				"login":      map[string]any{"username": "jdoe", "password": "myp@ssword123"},
				"secureNote": map[string]any{"type": 0}, "card": map[string]any{}, "identity": map[string]any{},
			})
		default:
			fail("fakebw: unknown get " + args[1])
		}

	case "encode":
		fmt.Print(base64.StdEncoding.EncodeToString(stdin))
		s.save()

	case "create", "edit":
		cmd := args[0]
		if s.injected(cmd) {
			s.save()
			fail("FetchError: request failed, reason: connect ETIMEDOUT")
		}
		s.requireUnlocked()
		payload := stdin
		if len(payload) == 0 && len(args) > 2 { // an argument would leak the key; tests assert it is unused
			payload = []byte(args[len(args)-1])
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(payload)))
		if err != nil {
			s.save()
			fail("Invalid input: " + err.Error())
		}
		var item map[string]any
		if err := json.Unmarshal(raw, &item); err != nil {
			s.save()
			fail("Invalid JSON: " + err.Error())
		}
		if cmd == "create" {
			s.NextID++
			item["id"] = fmt.Sprintf("id-%d", s.NextID)
			item["object"] = "item"
			s.Items = append(s.Items, item)
		} else {
			id := args[2]
			found := false
			for i, it := range s.Items {
				if it["id"] == id {
					item["id"] = id
					s.Items[i] = item
					found = true
				}
			}
			if !found {
				s.save()
				fail("Not found.")
			}
		}
		s.save()
		printJSON(item)

	case "lock":
		s.save()
		fmt.Println("Your vault is locked.")

	default:
		s.save()
		fail("fakebw: unknown command " + args[0])
	}
}
