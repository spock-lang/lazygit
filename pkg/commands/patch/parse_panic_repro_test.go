package patch

import (
	"testing"
)

func TestParseDoesNotPanicOnNonUnifiedAtAtLines(t *testing.T) {
	// Combined merge diffs emit "@@@ -1,2 -1,2 +1,3 @@@" and file content or custom headers
	// can contain lines starting with "@@" that do not match the 2-way unified hunk header.
	// Parse must not panic with index out of range in headerInfo.
	combined := "diff --cc foo.txt\n" +
		"index 1111111,2222222..3333333\n" +
		"--- a/foo.txt\n" +
		"+++ b/foo.txt\n" +
		"@@@ -1,2 -1,2 +1,3 @@@\n" +
		"  context\n" +
		"++added\n"

	p := Parse(combined)
	if p == nil {
		t.Fatal("Parse returned nil")
	}

	// Non-hunk "@@" line inside a valid hunk body must also be treated as a body line, not panic.
	normalWithAtAt := "diff --git a/a.txt b/a.txt\n" +
		"--- a/a.txt\n" +
		"+++ b/a.txt\n" +
		"@@ -1,2 +1,2 @@\n" +
		"@@ not a hunk header\n" +
		"-old\n" +
		"+new\n"

	p2 := Parse(normalWithAtAt)
	if len(p2.hunks) != 1 {
		t.Fatalf("expected 1 hunk, got %d", len(p2.hunks))
	}
}

func TestTransformHeaderDoesNotPanicWhenDevNullIsLastHeaderLine(t *testing.T) {
	p := Parse("--- /dev/null\n")
	out := p.Transform(TransformOpts{
		TurnAddedFilesIntoDiffAgainstEmptyFile: true,
	})
	if out == nil {
		t.Fatal("Transform returned nil")
	}
}
