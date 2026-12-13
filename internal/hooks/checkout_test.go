package hooks

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/dabstractor/stagecoach/internal/generate"
	"github.com/dabstractor/stagecoach/internal/git"
)

func TestPreCommitNestedCheckout(t *testing.T) {
	// A dependency pinned behind the tip, sharing a filename with the caller.
	dep, _, pin, _ := primeRunnerRepo(t)
	writeFile(t, dep, "a.go", "dependency tip\n")
	stageFile(t, dep, "a.go")
	makeEmptyCommit(t, dep, "advance dependency")
	t.Setenv("DEPENDENCY", shellPath(dep))
	t.Setenv("PIN", pin)

	main, _, parent, _ := primeRunnerRepo(t)
	linked := filepath.Join(t.TempDir(), "linked worktree")
	execGit(t, main, "worktree", "add", "--detach", linked, parent)
	for name, repo := range map[string]string{"main": main, "linked": linked} {
		t.Run(name, func(t *testing.T) {
			writeFile(t, repo, "a.go", "snapshot\n")
			stageFile(t, repo, "a.go")
			tree := writeTreeOf(t, repo)
			writeFile(t, repo, "later", "staged concurrently\n")
			stageFile(t, repo, "later")
			writeFile(t, repo, ".env", "local input\n")
			gitDir := execGit(t, repo, "rev-parse", "--absolute-git-dir")
			index := filepath.Join(gitDir, "index")
			before, err := os.ReadFile(index)
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("GIT_DIR", gitDir)
			t.Setenv("GIT_INDEX_FILE", index)
			installHook(t, main, "pre-commit", `set -eu
[ -z "${GIT_DIR+x}${GIT_INDEX_FILE+x}${GIT_WORK_TREE+x}${GIT_COMMON_DIR+x}" ]
[ "$(cat .env)" = 'local input' ]
[ "$(git show :a.go)" = snapshot ]
[ -z "$(git ls-files -- later)" ]
git clone -q --no-checkout "$DEPENDENCY" dep
git -C dep checkout -q "$PIN"
grep -q 'package x' dep/a.go
[ "$(git show :a.go)" = snapshot ]
echo formatted > a.go
git add a.go`)
			post, _, err := RunCommitHooks(context.Background(), git.New(repo), defaultCfg(), tree, parent, "msg", HookOpts{})
			if err != nil {
				t.Fatal(err)
			}
			if got := execGit(t, repo, "show", post+":a.go"); got != "formatted" {
				t.Fatalf("hook output = %q", got)
			}
			if got := execGit(t, repo, "ls-tree", "--name-only", post); got != "a.go" {
				t.Fatalf("snapshot swept other files: %q", got)
			}
			if got, err := os.ReadFile(filepath.Join(repo, "a.go")); err != nil || string(got) != "formatted\n" {
				t.Fatalf("working file = %q (%v)", got, err)
			}
			if after, err := os.ReadFile(index); err != nil || !bytes.Equal(before, after) {
				t.Fatalf("live index changed (%v)", err)
			}
			if paths, _ := filepath.Glob(filepath.Join(gitDir, "stagecoach-hook-*")); len(paths) != 0 {
				t.Fatalf("leaked checkout: %v", paths)
			}
		})
	}
}

func TestPreCommitIndexOnlyRemovalKeepsWorkingFile(t *testing.T) {
	repo, tree, parent, g := primeRunnerRepo(t)
	installHook(t, repo, "pre-commit", `git rm -q --cached a.go`)
	post, _, err := RunCommitHooks(context.Background(), g, defaultCfg(), tree, parent, "msg", HookOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if got := execGit(t, repo, "ls-tree", "--name-only", post); got != "" {
		t.Fatalf("staged removal was lost: %q", got)
	}
	if _, err := os.Stat(filepath.Join(repo, "a.go")); err != nil {
		t.Fatal(err)
	}
}

func TestPreCommitDoesNotOverwriteConflictingEdits(t *testing.T) {
	repo, tree, parent, g := primeRunnerRepo(t)
	writeFile(t, repo, "a.go", "unstaged edit\n")
	installHook(t, repo, "pre-commit", `echo formatted > a.go && git add a.go`)
	_, _, err := RunCommitHooks(context.Background(), g, defaultCfg(), tree, parent, "msg", HookOpts{})
	if !errors.Is(err, generate.ErrRescue) {
		t.Fatalf("conflicting edit: expected rescue, got %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(repo, "a.go")); err != nil || string(got) != "unstaged edit\n" {
		t.Fatalf("unstaged edit = %q (%v)", got, err)
	}
}
