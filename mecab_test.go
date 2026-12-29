package mecab

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

const (
	hello       = "こんにちは世界"
	helloWakati = "こんにちは 世界 \n"
	helloResult = "こんにちは\t感動詞,*,*,*,*,*,こんにちは,コンニチハ,コンニチワ\n" +
		"世界\t名詞,一般,*,*,*,*,世界,セカイ,セカイ\n" +
		"EOS\n"
)

// ipadic returns the directory of an IPA dictionary in UTF-8.
func ipadic(t testing.TB) string {
	t.Helper()
	if dir := os.Getenv("MECAB_DICDIR"); dir != "" {
		if !isFile(filepath.Join(dir, "sys.dic")) {
			t.Fatalf("no dictionary in MECAB_DICDIR: %s", dir)
		}
		return dir
	}
	for _, dir := range []string{
		"/var/lib/mecab/dic/ipadic-utf8",
		"/usr/local/lib/mecab/dic/ipadic",
		"/opt/homebrew/lib/mecab/dic/ipadic",
	} {
		if isFile(filepath.Join(dir, "sys.dic")) {
			return dir
		}
	}
	t.Skip("no IPA dictionary: set MECAB_DICDIR")
	return ""
}

func newTest(t testing.TB, format string) MeCab {
	t.Helper()
	args := map[string]string{"dicdir": ipadic(t)}
	if format != "" {
		args["output-format-type"] = format
	}
	m, err := New(args)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Destroy)
	return m
}

func TestParse(t *testing.T) {
	for format, want := range map[string]string{"": helloResult, "wakati": helloWakati} {
		got, err := newTest(t, format).Parse(hello)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", format, got, want)
		}
	}
}

func TestParseOddInput(t *testing.T) {
	m := newTest(t, "")
	for _, s := range []string{"", " ", "\n", "\xff\xfe", "a\x00b", "\xe3\x81", "𠮷野家🍣"} {
		if _, err := m.Parse(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	// It grows the memory of the engine many times.
	long := strings.Repeat("すもももももももものうち。", 20000)
	got, err := m.Parse(long)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(got, "\n"); n != 20000*8+1 {
		t.Errorf("got %d lines", n)
	}
	if got, _ := m.Parse(hello); got != helloResult {
		t.Errorf("after a long input: got %q", got)
	}
}

func TestNewError(t *testing.T) {
	dir := ipadic(t)
	for want, args := range map[string]map[string]string{
		"unknown format type [nothing]": {"dicdir": dir, "output-format-type": "nothing"},
		"no such file or directory":     {"dicdir": filepath.Join(t.TempDir(), "none")},
		"unrecognized option":           {"dicdir": dir, "no-such-option": "1"},
	} {
		_, err := New(args)
		var e *Error
		if !errors.As(err, &e) || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
}

// A dictionary that is cut short must be an error, not a crash.
func TestBrokenDictionary(t *testing.T) {
	dir := ipadic(t)
	for _, broken := range []string{"sys.dic", "matrix.bin", "char.bin", "unk.dic"} {
		tmp := t.TempDir()
		for _, name := range []string{"dicrc", "sys.dic", "matrix.bin", "char.bin", "unk.dic"} {
			if name != broken {
				if err := os.Symlink(filepath.Join(dir, name), filepath.Join(tmp, name)); err != nil {
					t.Skip(err)
				}
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tmp, name), b[:len(b)/2], 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := New(map[string]string{"dicdir": tmp}); err == nil {
			t.Errorf("%s: no error", broken)
		}
	}
}

func TestRelativePath(t *testing.T) {
	dir := ipadic(t)
	t.Chdir(filepath.Dir(dir))
	m, err := New(map[string]string{"dicdir": filepath.Base(dir)})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Destroy()
	if got, _ := m.Parse(hello); got != helloResult {
		t.Errorf("got %q", got)
	}
}

func TestRCFile(t *testing.T) {
	dir := ipadic(t)
	rc := filepath.Join(t.TempDir(), "mecabrc")
	if err := os.WriteFile(rc, []byte("dicdir = "+filepath.ToSlash(dir)+"\noutput-format-type = wakati\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(args map[string]string) {
		t.Helper()
		m, err := New(args)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Destroy()
		if got, _ := m.Parse(hello); got != helloWakati {
			t.Errorf("got %q", got)
		}
	}
	check(map[string]string{"rcfile": rc})
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("MECABRC", rc)
	check(nil)
}

// noSeek is an fs.FS whose files can only be read, a few bytes at a time.
type noSeek struct{ fs.FS }

type noSeekFile struct{ f fs.File }

func (n noSeek) Open(name string) (fs.File, error) {
	f, err := n.FS.Open(name)
	return noSeekFile{f}, err
}
func (f noSeekFile) Stat() (fs.FileInfo, error) { return f.f.Stat() }
func (f noSeekFile) Close() error               { return f.f.Close() }
func (f noSeekFile) Read(p []byte) (int, error) { return f.f.Read(p[:min(len(p), 65521)]) }

func TestFS(t *testing.T) {
	dir := ipadic(t)
	parent, base := filepath.Split(dir)
	for name, tt := range map[string]struct {
		fsys fs.FS
		args map[string]string
	}{
		"root":   {os.DirFS(dir), nil},
		"dicdir": {os.DirFS(parent), map[string]string{"dicdir": base}},
		"noseek": {noSeek{os.DirFS(dir)}, nil},
	} {
		m, err := NewFS(tt.fsys, tt.args)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got, _ := m.Parse(hello); got != helloResult {
			t.Errorf("%s: got %q", name, got)
		}
		m.Destroy()
	}
}

func TestParseToNode(t *testing.T) {
	node, err := newTest(t, "").ParseToNode(" こんにちは 世界")
	if err != nil {
		t.Fatal(err)
	}
	if node.Stat() != BOSNode || !node.Prev().IsZero() {
		t.Errorf("first node is %v", node.Stat())
	}
	node = node.Next()
	if node.Surface() != "こんにちは" || node.Length() != 15 || node.RLength() != 16 || !node.IsBest() || node.Stat() != NormalNode {
		t.Errorf("got %v %d %d", node, node.Length(), node.RLength())
	}
	if node.Cost() == 0 || node.Prev().Stat() != BOSNode {
		t.Errorf("cost %d, prev %v", node.Cost(), node.Prev())
	}
	node = node.Next()
	if node.String() != "世界\t名詞,一般,*,*,*,*,世界,セカイ,セカイ" {
		t.Errorf("got %v", node)
	}
	node = node.Next()
	if node.Stat() != EOSNode || !node.Next().IsZero() {
		t.Errorf("last node is %v", node.Stat())
	}
}

func TestLattice(t *testing.T) {
	m := newTest(t, "wakati")
	l, err := NewLattice()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Destroy()
	if l.IsAvailable() || l.String() != "" || l.Next() || !l.BOSNode().IsZero() {
		t.Error("a new lattice has a result")
	}
	l.SetSentence(hello)
	l.AddRequestType(RequestTypeNBest)
	if l.Sentence() != hello || l.RequestType() != RequestTypeOneBest|RequestTypeNBest {
		t.Errorf("got %q %v", l.Sentence(), l.RequestType())
	}
	if err := m.ParseLattice(l); err != nil {
		t.Fatal(err)
	}
	if got := l.String(); got != helloResult {
		t.Errorf("got %q", got)
	}
	if l.Sentence() != hello || l.EOSNode().Stat() != EOSNode {
		t.Errorf("got %q %v", l.Sentence(), l.EOSNode().Stat())
	}
	n := 0
	for n < 5 && l.Next() {
		n++
	}
	if n != 5 {
		t.Errorf("%d more results", n)
	}

	// Another parser is another engine.
	if err := newTest(t, "").ParseLattice(l); err != nil {
		t.Fatal(err)
	}
	if got := l.String(); got != helloResult {
		t.Errorf("another parser: got %q", got)
	}

	l.Clear()
	if l.IsAvailable() || l.String() != "" || l.Next() || !l.EOSNode().IsZero() {
		t.Error("a cleared lattice has a result")
	}
	l.SetSentence("世界")
	if l.String() != "" {
		t.Errorf("not parsed: got %q", l.String())
	}
}

func TestMarginalProb(t *testing.T) {
	m := newTest(t, "")
	l, _ := NewLattice()
	defer l.Destroy()
	l.AddRequestType(RequestTypeMarginalProb)
	l.SetSentence(hello)
	if err := m.ParseLattice(l); err != nil {
		t.Fatal(err)
	}
	if p := l.BOSNode().Next().Prob(); p <= 0 || p > 1 {
		t.Errorf("got %v", p)
	}
}

func TestModel(t *testing.T) {
	dir := ipadic(t)
	open := func(format string) Model {
		m, err := NewModel(map[string]string{"dicdir": dir, "output-format-type": format})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	model := open("wakati")
	m, err := model.NewMeCab()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Destroy()
	if got, _ := m.Parse(hello); got != helloWakati {
		t.Errorf("got %q", got)
	}
	l, err := model.NewLattice()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Destroy()
	l.SetSentence(hello)
	if err := m.ParseLattice(l); err != nil {
		t.Fatal(err)
	}
	if got := l.String(); got != helloWakati {
		t.Errorf("lattice: got %q", got)
	}

	model2 := open("yomi")
	if err := model.Swap(model2); err != nil {
		t.Fatal(err)
	}
	model2.Destroy()
	if got, _ := m.Parse(hello); got != "コンニチハセカイ\n" {
		t.Errorf("after Swap: got %q", got)
	}
	model.Destroy()
	if got, _ := m.Parse(hello); got != "コンニチハセカイ\n" {
		t.Errorf("after Destroy of the model: got %q", got)
	}
}

func TestConcurrent(t *testing.T) {
	model, err := NewModel(map[string]string{"dicdir": ipadic(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer model.Destroy()
	shared, err := model.NewMeCab()
	if err != nil {
		t.Fatal(err)
	}
	defer shared.Destroy()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m, err := model.NewMeCab()
			if err != nil {
				t.Error(err)
				return
			}
			for range 50 {
				if got, err := m.Parse(hello); err != nil || got != helloResult {
					t.Errorf("got %q, %v", got, err)
				}
				l, _ := NewLattice()
				l.SetSentence(strings.Repeat(hello, i+1))
				if err := shared.ParseLattice(l); err != nil {
					t.Error(err)
				}
				n := 0
				for node := l.BOSNode().Next(); node.Stat() != EOSNode; node = node.Next() {
					n++
				}
				if n != 2*(i+1) {
					t.Errorf("%d nodes, want %d", n, 2*(i+1))
				}
			}
			// The finalizers free m and the lattices.
			runtime.GC()
		}()
	}
	wg.Wait()
}

func TestDestroyed(t *testing.T) {
	m := newTest(t, "")
	m.Destroy()
	m.Destroy()
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	m.Parse(hello)
}

// TestRelease checks that the memory of a model is released with its last
// user, not before.
func TestRelease(t *testing.T) {
	model, err := NewModel(map[string]string{"dicdir": ipadic(t)})
	if err != nil {
		t.Fatal(err)
	}
	c := model.m.core()
	tagger, err := model.NewMeCab()
	if err != nil {
		t.Fatal(err)
	}
	lattice, err := model.NewLattice()
	if err != nil {
		t.Fatal(err)
	}
	model.Destroy()
	model.Destroy()
	node, err := tagger.ParseToNode(hello)
	if err != nil {
		t.Fatal(err)
	}
	lattice.SetSentence(hello)
	if err := tagger.ParseLattice(lattice); err != nil {
		t.Fatal(err)
	}
	tagger.Destroy()
	tagger.Destroy()
	if got := lattice.BOSNode().Next().Surface(); got != "こんにちは" {
		t.Errorf("got %q", got)
	}
	if c.users != 1 {
		t.Errorf("%d users", c.users)
	}
	lattice.Destroy()
	if c.users != 0 {
		t.Errorf("%d users after Destroy", c.users)
	}
	defer func() {
		if r := recover(); r != errReleased {
			t.Errorf("Surface: %v", r)
		}
	}()
	node.Surface()
}

// TestCommand compares with the mecab command, if there is one.
func TestCommand(t *testing.T) {
	mecab, err := exec.LookPath("mecab")
	if err != nil {
		t.Skip(err)
	}
	dir := ipadic(t)
	text, err := os.ReadFile("testdata/text.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"", "wakati", "yomi", "chasen", "dump"} {
		args := []string{"-r", os.DevNull, "-d", dir}
		if format != "" {
			args = append(args, "-O", format)
		}
		cmd := exec.Command(mecab, args...)
		cmd.Stdin = strings.NewReader(string(text))
		want, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		m := newTest(t, format)
		var got strings.Builder
		for line := range strings.Lines(string(text)) {
			s, err := m.Parse(strings.TrimSuffix(line, "\n"))
			if err != nil {
				t.Fatal(err)
			}
			got.WriteString(s)
		}
		if got.String() != string(want) {
			t.Errorf("%q: the output differs", format)
		}
	}
}

func BenchmarkNew(b *testing.B) {
	args := map[string]string{"dicdir": ipadic(b)}
	for b.Loop() {
		m, err := New(args)
		if err != nil {
			b.Fatal(err)
		}
		m.Destroy()
	}
}

func BenchmarkParse(b *testing.B) {
	m := newTest(b, "")
	text, err := os.ReadFile("testdata/text.txt")
	if err != nil {
		b.Fatal(err)
	}
	lines := strings.Split(string(text), "\n")
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		for _, line := range lines {
			if _, err := m.Parse(line); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkParseToNode(b *testing.B) {
	m := newTest(b, "")
	b.ReportAllocs()
	for b.Loop() {
		node, _ := m.ParseToNode(hello)
		for ; !node.IsZero(); node = node.Next() {
			node.Surface()
		}
	}
}
