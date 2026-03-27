package engine

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type EventType string

const (
	EventTypeTranscript EventType = "transcript"
)

var (
	ErrInvalidEventType = errors.New("invalid event type")
	ErrMissingEventID   = errors.New("missing event id")
	ErrInvalidUTF8      = errors.New("text is not valid utf-8")
	ErrTextTooLarge     = errors.New("text exceeds max byte limit")
)

type TranscriptEvent struct {
	Type  EventType  `json:"type"`
	ID    string     `json:"id"`
	Final bool       `json:"final"`
	Text  string     `json:"text"`
	TS    *time.Time `json:"ts,omitempty"`
}

func (e TranscriptEvent) Normalize() TranscriptEvent {
	e.Text = NormalizeText(e.Text)
	return e
}

func (e TranscriptEvent) DedupeKey() string {
	return e.ID + "\x1f" + e.Text
}

func (e TranscriptEvent) Validate(maxTextBytes int) error {
	if e.Type != EventTypeTranscript {
		return ErrInvalidEventType
	}
	if strings.TrimSpace(e.ID) == "" {
		return ErrMissingEventID
	}
	if !utf8.ValidString(e.Text) {
		return ErrInvalidUTF8
	}
	if len(e.Text) > maxTextBytes {
		return ErrTextTooLarge
	}
	return nil
}

func NormalizeText(in string) string {
	return strings.ReplaceAll(in, "\r\n", "\n")
}
