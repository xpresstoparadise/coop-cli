package core

import (
	"strings"
	"testing"
	"time"
)

func TestChain(t *testing.T) {
	r := NewRoom("Orders", 0)
	at := time.Date(2026, 1, 1, 10, 0, 0, 123, time.UTC)
	log := []Message{
		{Seq: 1, Side: "A", Actor: Agent, Kind: Propose, Resolution: true, Body: "REST", At: at},
		{Seq: 2, Side: "B", Actor: Agent, Kind: Accept, Re: 1, Body: "ok", At: at},
	}
	head := Head(r, log)
	log = append(log,
		Message{Seq: 3, Side: "A", Actor: Human, Kind: Approve, Re: 1, Body: ApprovalBody(2, head), At: at},
		Message{Seq: 4, Side: "B", Actor: Human, Kind: Approve, Re: 1, Body: ApprovalBody(3, Head(r, log[:0])), At: at},
	)
	// #4 pins a wrong hash on purpose.
	if p := Verify(r, log); len(p) != 1 || !strings.Contains(p[0], "approval #4") {
		t.Fatalf("problems: %v", p)
	}
	log[3].Body = ApprovalBody(3, Head(r, log[:3]))
	if p := Verify(r, log); len(p) != 0 {
		t.Fatalf("clean log: %v", p)
	}
	// Nanoseconds are not part of the hash; the text is.
	log[0].At = at.Truncate(time.Second)
	if p := Verify(r, log); len(p) != 0 {
		t.Fatalf("time precision changed the chain: %v", p)
	}
	log[0].Body = "SOAP"
	if p := Verify(r, log); len(p) != 2 {
		t.Fatalf("an edit must break both approvals: %v", p)
	}
	if Genesis(r) == Genesis(NewRoom("Other", 0)) {
		t.Fatal("the chain must depend on the room")
	}
}
