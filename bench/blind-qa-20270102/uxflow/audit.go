package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	anyPath  = regexp.MustCompile(`(?:\b[A-Za-z]:[\\/]+|/[a-z]/)[^\s"'` + "`" + `;|)<>]+`)
	reaching = regexp.MustCompile(`\bgit (log|show|diff|grep|ls|branch|status)\b|\.\./\.\.|\bcurl\b|\bgh \b|\bpulse\b`)
)

// audit lists every tool call of an agent transcript that names a path outside the allowed folders or reaches for
// something else, and counts calls and tokens. It reads what the agent asked for, not what its context was given.
func audit(transcript string, allowed []string) error {
	file, err := os.Open(transcript)
	if err != nil {
		return err
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 64<<20)
	calls, outside := 0, 0
	used, models, last := map[string]int{}, map[string]bool{}, map[string]map[string]any{}
	for lines.Scan() {
		var l struct {
			Message struct {
				ID      string          `json:"id"`
				Model   string          `json:"model"`
				Content json.RawMessage `json:"content"`
				Usage   map[string]any  `json:"usage"`
			} `json:"message"`
		}
		if json.Unmarshal(lines.Bytes(), &l) != nil {
			continue
		}
		if l.Message.Model != "" {
			models[l.Message.Model] = true
		}
		if l.Message.ID != "" && l.Message.Usage != nil {
			last[l.Message.ID] = l.Message.Usage // a message is logged in parts; the last has the full count
		}
		var content []struct {
			Type  string          `json:"type"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		}
		if json.Unmarshal(l.Message.Content, &content) != nil {
			continue
		}
		for _, c := range content {
			if c.Type != "tool_use" {
				continue
			}
			calls++
			text := strings.ReplaceAll(string(c.Input), `\\`, "/")
			var bad []string
			for _, p := range anyPath.FindAllString(text, -1) {
				p = strings.ToLower(strings.ReplaceAll(p, `\`, "/"))
				if rest, ok := strings.CutPrefix(p, "/d/"); ok {
					p = "d:/" + rest
				}
				ok := false
				for _, a := range allowed {
					ok = ok || strings.HasPrefix(p, strings.ToLower(a))
				}
				if !ok {
					bad = append(bad, p)
				}
			}
			if len(bad) > 0 || reaching.MatchString(text) {
				outside++
				if len(text) > 300 {
					text = text[:300]
				}
				fmt.Printf("%s %v %s\n", c.Name, bad, text)
			}
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	for _, usage := range last {
		for _, k := range []string{"input_tokens", "cache_creation_input_tokens", "cache_read_input_tokens", "output_tokens"} {
			if n, ok := usage[k].(float64); ok {
				used[k] += int(n)
			}
		}
	}
	fmt.Printf("tool calls %d, to look at %d, models %v, tokens %v\n", calls, outside, models, used)
	return nil
}
