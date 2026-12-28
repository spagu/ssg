package generator

// Reading `poll:` blocks out of front matter (#520). The poll worker accepts
// votes only for polls it knows, with their number of answers and closing
// time; the build reads them from the pages that declare them, so a poll is
// written once, in the page, and never in a second file that can drift.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// The limits both sides apply: the worker refuses a registry entry outside
// them (workers/poll/functions/api/poll/_registry.ts, _input.ts).
const (
	pollMaxAnswers  = 20
	pollMaxQuestion = 300 // characters
	pollMaxAnswer   = 200
	pollMaxNote     = 500
)

// pollIDRe is the id rule the worker applies too: letters, digits, "-" and
// "_", starting with a letter or digit, at most 64 characters — safe in a URL,
// a localStorage key and an HTML attribute without escaping.
var pollIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// pollEntry is one poll as the worker reads it.
type pollEntry struct {
	ID      string `json:"id"`
	Answers int    `json:"answers"`
	Closes  string `json:"closes,omitempty"` // RFC 3339, UTC
}

// pollSource is one page's `poll:` value and the file it came from.
type pollSource struct {
	file string
	poll interface{}
}

// collectPolls checks every declaration and returns the registry entries,
// sorted by id, with a finding for each problem. A poll with a problem is
// left out, so the worker answers unknown_poll rather than accept votes for
// something the page does not show. Two pages may share an id (two language
// versions of one poll, one result) when they agree on the number of answers
// and the closing time; the first in file order wins otherwise.
func collectPolls(sources []pollSource) ([]pollEntry, []finding) {
	sort.SliceStable(sources, func(i, j int) bool { return sources[i].file < sources[j].file })
	byID := map[string]pollEntry{}
	firstFile := map[string]string{}
	var findings []finding
	for _, s := range sources {
		entry, problem := readPollBlock(s.poll)
		if problem != "" {
			findings = append(findings, finding{file: s.file, detail: "poll: " + problem})
			continue
		}
		if prev, ok := byID[entry.ID]; ok {
			if prev != entry {
				findings = append(findings, finding{file: s.file, detail: fmt.Sprintf(
					"poll %q is also declared in %s with %d answers and closes %q — two pages may share a poll only with the same number of answers and closing time; this declaration is ignored",
					entry.ID, firstFile[entry.ID], prev.Answers, prev.Closes)})
			}
			continue
		}
		byID[entry.ID] = entry
		firstFile[entry.ID] = s.file
	}
	out := make([]pollEntry, 0, len(byID))
	for _, e := range byID {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, findings
}

// readPollBlock validates one `poll:` value, returning the entry or what is
// wrong with it.
func readPollBlock(raw interface{}) (pollEntry, string) {
	block, ok := raw.(map[string]interface{})
	if !ok {
		return pollEntry{}, "the value is not a map with id, question and answers"
	}
	id, _ := scalarText(block["id"])
	if id == "" {
		return pollEntry{}, "id is missing"
	}
	if !pollIDRe.MatchString(id) {
		return pollEntry{}, fmt.Sprintf("id %q may hold only letters, digits, - and _ (at most 64, starting with a letter or digit)", id)
	}
	if q, _ := scalarText(block["question"]); strings.TrimSpace(q) == "" {
		return pollEntry{}, "question is missing"
	} else if utf8.RuneCountInString(q) > pollMaxQuestion {
		return pollEntry{}, fmt.Sprintf("question is longer than %d characters", pollMaxQuestion)
	}
	if note, _ := scalarText(block["note"]); utf8.RuneCountInString(note) > pollMaxNote {
		return pollEntry{}, fmt.Sprintf("note is longer than %d characters", pollMaxNote)
	}
	answers, problem := pollAnswers(block["answers"])
	if problem != "" {
		return pollEntry{}, problem
	}
	closes, problem := pollCloses(block["closes"])
	if problem != "" {
		return pollEntry{}, problem
	}
	return pollEntry{ID: id, Answers: answers, Closes: closes}, ""
}

// pollAnswers counts the answers, each a non-empty text within the limit.
func pollAnswers(raw interface{}) (int, string) {
	list, _ := raw.([]interface{})
	if len(list) < 2 {
		return 0, "answers needs at least 2 entries"
	}
	if len(list) > pollMaxAnswers {
		return 0, fmt.Sprintf("answers has %d entries, at most %d are allowed", len(list), pollMaxAnswers)
	}
	for i, a := range list {
		text, ok := scalarText(a)
		if !ok || strings.TrimSpace(text) == "" {
			return 0, fmt.Sprintf("answer %d is empty or not text", i+1)
		}
		if utf8.RuneCountInString(text) > pollMaxAnswer {
			return 0, fmt.Sprintf("answer %d is longer than %d characters", i+1, pollMaxAnswer)
		}
	}
	return len(list), ""
}

// pollCloses reads the optional closing time: an RFC 3339 string, or a
// timestamp YAML already parsed. Without a zone it would mean a different
// moment on every build machine, so a zone is required.
func pollCloses(raw interface{}) (string, string) {
	switch v := raw.(type) {
	case nil:
		return "", ""
	case time.Time:
		return v.UTC().Format(time.RFC3339), ""
	case string:
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(v))
		if err != nil {
			return "", fmt.Sprintf("closes %q is not an RFC 3339 time with a zone, like 2027-01-03T23:00:00Z", v)
		}
		return t.UTC().Format(time.RFC3339), ""
	}
	return "", fmt.Sprintf("closes %v is not an RFC 3339 time with a zone, like 2027-01-03T23:00:00Z", raw)
}

// scalarText is a YAML scalar as text: a string as written, a number or a
// boolean as printed (an unquoted `- 2027` is an answer too). Maps and lists
// are not text.
func scalarText(v interface{}) (string, bool) {
	switch s := v.(type) {
	case string:
		return s, true
	case int, int64, uint64, float64, bool:
		return fmt.Sprint(s), true
	}
	return "", false
}
