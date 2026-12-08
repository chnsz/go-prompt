package prompt

import "testing"

type nopWriter struct {
	VT100Writer
}

func (nopWriter) Flush() error { return nil }

func newFlagTestPrompt() *Prompt {
	w := &nopWriter{}
	registerConsoleWriter(w)
	return &Prompt{
		buf: NewBuffer(),
		renderer: &Render{
			prefix:             "> ",
			out:                w,
			row:                24,
			col:                80,
			livePrefixCallback: func() (string, bool) { return "", false },
		},
		history:     NewHistory(),
		completion:  NewCompletionManager(func(Document) []Suggest { return nil }, 6),
		keyBindMode: EmacsKeyBind,
	}
}

func TestControlCSetsStateFlags(t *testing.T) {
	IsControlC = false
	IsNeedPrint = false
	t.Cleanup(func() {
		IsControlC = false
		IsNeedPrint = false
	})

	p := newFlagTestPrompt()
	shouldExit, exec := p.feed([]byte{0x03})
	if shouldExit || exec != nil {
		t.Fatalf("Ctrl+C should abandon the line, shouldExit=%v exec=%v", shouldExit, exec)
	}
	if !IsControlC {
		t.Fatal("IsControlC was not set")
	}
	if IsNeedPrint {
		t.Fatal("the first Ctrl+C should not ask for the quit hint")
	}
	if p.buf.Text() != "" {
		t.Fatalf("buffer = %q, want empty", p.buf.Text())
	}
}

func TestDoubleCtrlCPrintsQuitHint(t *testing.T) {
	IsControlC = false
	IsNeedPrint = false
	t.Cleanup(func() {
		IsControlC = false
		IsNeedPrint = false
	})

	printed := 0
	p := newFlagTestPrompt()
	p.quitHintPrinter = func() { printed++ }

	p.feed([]byte{0x03})
	if printed != 0 {
		t.Fatalf("printer calls = %d after the first Ctrl+C, want 0", printed)
	}
	p.feed([]byte{0x03})
	if printed != 1 {
		t.Fatalf("printer calls = %d after the second Ctrl+C, want 1", printed)
	}
	if IsNeedPrint {
		t.Fatal("IsNeedPrint stayed set after QuitHintPrinter ran")
	}

	p.feed([]byte{0x03})
	p.feed([]byte{'x'})
	p.feed([]byte{0x03})
	if printed != 1 {
		t.Fatalf("printer calls = %d after a key broke the streak, want 1", printed)
	}

	p.feed([]byte{'a'})
	p.feed([]byte{0x03})
	p.feed([]byte{0x03})
	if printed != 2 {
		t.Fatalf("printer calls = %d, want 2", printed)
	}
}

func TestControlLSetsNeedPrint(t *testing.T) {
	IsControlC = false
	IsNeedPrint = false
	t.Cleanup(func() {
		IsControlC = false
		IsNeedPrint = false
	})

	p := newFlagTestPrompt()
	p.buf.InsertText("keep", false, true)
	shouldExit, exec := p.feed([]byte{0x0c})
	if shouldExit || exec != nil {
		t.Fatalf("Ctrl+L should only clear the screen, shouldExit=%v exec=%v", shouldExit, exec)
	}
	if IsControlC {
		t.Fatal("Ctrl+L set IsControlC")
	}
	if !IsNeedPrint {
		t.Fatal("IsNeedPrint was not set")
	}
	if p.buf.Text() != "keep" {
		t.Fatalf("buffer = %q, want keep", p.buf.Text())
	}
}
