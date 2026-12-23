// Reproduces the external-provider ref-publication failure using disposable Git storage.
// Checks that staging and ref changes preserve unrelated data on failure.
package projectgit

import (
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/osfs"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/cache"
	"github.com/go-git/go-git/v5/storage/filesystem"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failingRename struct{ billy.Filesystem }

func (f failingRename) Rename(string, string) error {
	return errors.New("simulated provider failure")
}
func TestReferenceReplacementFailurePreservesOriginal(t *testing.T) {
	dir := t.TempDir()
	fs := failingRename{osfs.New(dir, osfs.WithBoundOS())}
	s := workspaceStorage{Storage: filesystem.NewStorage(fs, cache.NewObjectLRUDefault()), meta: fs}
	name := plumbing.NewBranchReferenceName("main")
	old := plumbing.NewHashReference(name, plumbing.NewHash("1111111111111111111111111111111111111111"))
	requirePath := filepath.Join(dir, "refs", "heads", "main")
	err := os.MkdirAll(filepath.Dir(requirePath), 0700)
	if err != nil {
		t.Fatal(err)
	}
	expected := old.Hash().String() + "\n"
	err = os.WriteFile(requirePath, []byte(expected), 0600)
	if err != nil {
		t.Fatal(err)
	}
	fresh := plumbing.NewHashReference(name, plumbing.NewHash("2222222222222222222222222222222222222222"))
	err = s.CheckAndSetReference(fresh, old)
	if err == nil {
		t.Fatal("expected provider failure")
	}
	b, err := os.ReadFile(requirePath)
	if err != nil || string(b) != expected {
		t.Fatal("damaged previous ref", err)
	}
	_, err = os.Stat(requirePath + ".lock")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatal("leaked lock")
	}
}

// Simulate provider acknowledgement loss after the rename took effect.
type lostPublication struct {
	billy.Filesystem
	target string
}

func (f *lostPublication) Rename(from, to string) error {
	err := f.Filesystem.Rename(from, to)
	if err == nil && f.target != "" && to == f.target {
		f.target = ""
		return errors.New("fixture lost acknowledgement")
	}
	return err
}

func TestWorkspaceGitPublicationRecovery(t *testing.T) {
	meta := &lostPublication{Filesystem: memfs.New()}
	work := memfs.New()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	open := func() *git.Repository {
		t.Helper()
		repo, err := git.Open(filesystem.NewStorage(meta, cache.NewObjectLRUDefault()), work)
		check(err)
		return repo
	}
	_, err := git.Init(filesystem.NewStorage(meta, cache.NewObjectLRUDefault()), work)
	check(err)
	const path = "example.txt"
	current := ""
	write := func(body string) {
		t.Helper()
		f, err := work.Create(path)
		check(err)
		_, err = f.Write([]byte(body))
		check(err)
		check(f.Close())
		current = body
	}
	q := domain.WorkspaceRequest{Path: path, Base: Digest("reviewed"), Action: "stage"}
	apply := func() error {
		_, err := GitOnFilesystems(t.Context(), meta, work, q, func(string) (string, error) {
			return current, nil
		})
		return err
	}
	lost := func(target string) {
		t.Helper()
		meta.target = target
		err := apply()
		if err == nil || meta.target != "" || !strings.Contains(err.Error(), "fixture lost acknowledgement") {
			t.Fatal("publication did not reach the acknowledgement boundary", err)
		}
	}
	write("reviewed")
	lost("index")
	write("changed")
	if apply() == nil {
		t.Fatal("stale stage replaced the reviewed contents")
	}
	idx, err := open().Storer.Index()
	check(err)
	entry, err := idx.Entry(path)
	check(err)
	if entry.Hash != plumbing.ComputeHash(plumbing.BlobObject, []byte("reviewed")) {
		t.Fatal("previously staged bytes lost")
	}
	q.Action = "commit"
	q.Argument = "fixture"
	if apply() == nil {
		t.Fatal("changed working file accepted")
	}
	write("reviewed")
	head, err := open().Reference(plumbing.HEAD, false)
	check(err)
	lost(head.Target().String())
	first, err := open().Head()
	check(err)
	if apply() == nil {
		t.Fatal("duplicate commit accepted")
	}
	repo := open()
	last, err := repo.Head()
	check(err)
	commit, err := repo.CommitObject(last.Hash())
	check(err)
	file, err := commit.File(path)
	check(err)
	body, err := file.Contents()
	check(err)
	if last.Hash() != first.Hash() || commit.NumParents() != 0 || body != "reviewed" {
		t.Fatal("lost acknowledgement changed commit history or contents")
	}
}
