package core

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The minutes form a hash chain (issue #13): each message's hash covers the
// previous hash and the message, starting from a hash of the room. Both
// sides compute the same chain from the same log, so a head hash written
// into an approval or an agreement pins the exact conversation: an edit of
// any earlier message changes every later hash.

// Genesis is the hash the chain starts from: the room itself.
func Genesis(r Room) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("coop room v1\n%s\n%s\n%d", r.Topic, strings.Join(r.Sides, ","), r.TurnBudget)))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// NextHash is the hash of m following prev. Times count to the second, the
// precision every backend keeps.
func NextHash(prev string, m Message) string {
	at := ""
	if !m.At.IsZero() {
		at = m.At.UTC().Truncate(time.Second).Format(time.RFC3339)
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\n%d\n%s\n%s\n%s\n%d\n%t\n%s\n%d:%s",
		prev, m.Seq, m.Side, m.Actor, m.Kind, m.Re, m.Resolution, at, len(m.Body), m.Body)))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Chain returns the hash after each message: Chain(r, log)[i] covers log[:i+1].
func Chain(r Room, log []Message) []string {
	out := make([]string, len(log))
	h := Genesis(r)
	for i, m := range log {
		h = NextHash(h, m)
		out[i] = h
	}
	return out
}

// Head is the hash covering the whole log.
func Head(r Room, log []Message) string {
	if len(log) == 0 {
		return Genesis(r)
	}
	c := Chain(r, log)
	return c[len(c)-1]
}

// ApprovalBody is the body of an approval that pins the log up to seq.
func ApprovalBody(seq int, head string) string {
	return fmt.Sprintf("approved; log #%d %s", seq, head)
}

var approvalPin = regexp.MustCompile(`log #(\d+) (sha256:[0-9a-f]{64})`)

// ApprovalPin reads the seq and head an approval pinned, if any.
func ApprovalPin(body string) (int, string, bool) {
	m := approvalPin.FindStringSubmatch(body)
	if m == nil {
		return 0, "", false
	}
	n, _ := strconv.Atoi(m[1])
	return n, m[2], true
}

// Verify checks that every approval's pin matches the chain of log and
// that it pins at least the resolution it approves. It returns the
// problems found; none means the log is consistent.
func Verify(r Room, log []Message) []string {
	chain := Chain(r, log)
	var problems []string
	for i, m := range log {
		if m.Kind != Approve {
			continue
		}
		seq, head, ok := ApprovalPin(m.Body)
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("approval #%d pins no log hash (made by an older coop)", m.Seq))
		case seq < 1 || seq > i:
			problems = append(problems, fmt.Sprintf("approval #%d pins #%d, which is not before it", m.Seq, seq))
		case chain[seq-1] != head:
			problems = append(problems, fmt.Sprintf("approval #%d: the log up to #%d has changed since it was approved", m.Seq, seq))
		case m.Re != 0 && seq < m.Re:
			problems = append(problems, fmt.Sprintf("approval #%d pins #%d, before the resolution #%d it approves", m.Seq, seq, m.Re))
		}
	}
	return problems
}
