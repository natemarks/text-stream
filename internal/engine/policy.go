package engine

type Policy struct {
	CommitFinalOnly bool
}

func DefaultPolicy() Policy {
	return Policy{CommitFinalOnly: true}
}

func (p Policy) ShouldCommit(evt TranscriptEvent) bool {
	if evt.Type != EventTypeTranscript {
		return false
	}
	if p.CommitFinalOnly {
		return evt.Final
	}
	return true
}
