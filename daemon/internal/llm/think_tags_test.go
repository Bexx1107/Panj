package llm

import (
	"strings"
	"testing"
)

// Built by concatenation so literal delimiter markup survives editors/tooling
// that normalize pseudo-XML tags in source text.
var (
	defaultOpenTag  = "<" + "think" + ">"
	defaultCloseTag = "<" + "/think" + ">"
)

func TestThinkStreamParserCustomTags(t *testing.T) {
	var streamedContent, streamedThinking strings.Builder
	cb := StreamCallbacks{
		OnText:     func(chunk string) { streamedContent.WriteString(chunk) },
		OnThinking: func(chunk string) { streamedThinking.WriteString(chunk) },
	}
	parser := NewThinkStreamParser(cb).WithTags("<reasoning>", "</reasoning>")

	parser.FeedContent("Odgovor: ")
	parser.FeedContent("<reas")
	parser.FeedContent("oning>Mislim, da je")
	parser.FeedContent(" odgovor 42.")
	parser.FeedContent("</reaso")
	parser.FeedContent("ning> Končni odgovor.")
	parser.Flush()

	content, thinking := parser.Result()
	if thinking != "Mislim, da je odgovor 42." {
		t.Errorf("thinking = %q; want %q", thinking, "Mislim, da je odgovor 42.")
	}
	if content != "Odgovor:  Končni odgovor." {
		t.Errorf("content = %q; want %q", content, "Odgovor:  Končni odgovor.")
	}
	if streamedContent.String() != content {
		t.Errorf("streamed content = %q; want %q", streamedContent.String(), content)
	}
	if streamedThinking.String() != thinking {
		t.Errorf("streamed thinking = %q; want %q", streamedThinking.String(), thinking)
	}
}

func TestThinkStreamParserCustomOpenOnly(t *testing.T) {
	// Only an open tag is configured; the default closing tag must still work.
	var thinking, content strings.Builder
	parser := NewThinkStreamParser(StreamCallbacks{
		OnText:     func(chunk string) { content.WriteString(chunk) },
		OnThinking: func(chunk string) { thinking.WriteString(chunk) },
	}).WithTags("<<THINK>>", "")

	parser.FeedContent("<<THINK>>koraki")
	parser.FeedContent(defaultCloseTag + "rezultat")
	parser.Flush()

	gotContent, gotThinking := parser.Result()
	if gotThinking != "koraki" {
		t.Errorf("thinking = %q; want %q", gotThinking, "koraki")
	}
	if gotContent != "rezultat" {
		t.Errorf("content = %q; want %q", gotContent, "rezultat")
	}
	if thinking.String() != gotThinking || content.String() != gotContent {
		t.Errorf("stream mismatch: thinking=%q content=%q", thinking.String(), content.String())
	}
}

func TestThinkStreamParserDefaultAliasesStillWorkWithCustomTags(t *testing.T) {
	parser := NewThinkStreamParser(StreamCallbacks{}).WithTags("<reasoning>", "</reasoning>")
	parser.FeedContent("<|channel>thought\nsklep<channel|>odgovor")
	parser.Flush()

	content, thinking := parser.Result()
	if thinking != "sklep" {
		t.Errorf("thinking = %q; want %q", thinking, "sklep")
	}
	if content != "odgovor" {
		t.Errorf("content = %q; want %q", content, "odgovor")
	}
}

func TestThinkStreamParserEmptyTagsKeepDefaults(t *testing.T) {
	parser := NewThinkStreamParser(StreamCallbacks{}).WithTags("  ", "")
	parser.FeedContent("before " + defaultOpenTag + "inner" + defaultCloseTag + " after")
	parser.Flush()

	content, thinking := parser.Result()
	if thinking != "inner" {
		t.Errorf("thinking = %q; want %q", thinking, "inner")
	}
	if content != "before  after" {
		t.Errorf("content = %q; want %q", content, "before  after")
	}
}
