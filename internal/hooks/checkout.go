package hooks

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dabstractor/stagecoach/internal/git"
)

// Let Git discover the checkout from the command's CWD. These variables can
// also be inherited when stagecoach itself was started by a Git client.
func checkoutEnv(cmd *exec.Cmd) []string {
	env := cmd.Environ() // includes the PWD corresponding to cmd.Dir
	out := env[:0]
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX",
			"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_IMPLICIT_WORK_TREE",
			"GIT_SHALLOW_FILE", "GIT_GRAFT_FILE", "GIT_REPLACE_REF_BASE":
			continue
		}
		out = append(out, entry)
	}
	return out
}

func checkoutGit(ctx context.Context, dir string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = checkoutEnv(cmd)
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// Give pre-commit a private HEAD and default index, sharing objects and refs
// through Git's commondir mechanism. Unlike `git worktree add`, this needs no
// commit (unborn HEAD works), registration, branch switch or post-checkout hook.
// Both the checkout and its metadata live below the caller's git dir, so a
// container mounting the checkout and common dir can discover them too.
func prepareCheckout(ctx context.Context, g git.Git, gitDir, source, checkout, tree string) error {
	meta := filepath.Join(checkout, ".git")
	if err := os.Mkdir(meta, 0o700); err != nil {
		return err
	}
	common, err := checkoutGit(ctx, source, nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(meta, "commondir"), common, 0o600); err != nil {
		return err
	}
	head, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(meta, "HEAD"), head, 0o600); err != nil {
		return err
	}
	if err := g.ReadTreeInto(ctx, tree, filepath.Join(meta, "index")); err != nil {
		return err
	}
	if _, err := checkoutGit(ctx, checkout, nil, "checkout-index", "--all", "--index"); err != nil {
		return err
	}
	return includeLocalFiles(ctx, source, checkout)
}

// Make local hook inputs (e.g. .env, ignored tools and dependency directories)
// available without recursively copying caches or following symlinks. Never
// replace a snapshot entry, even if it was removed from the live index.
func includeLocalFiles(ctx context.Context, source, checkout string) error {
	// Use the snapshot's index for this scan, too. In particular, never
	// descend into a directory that's a tracked symlink in the snapshot.
	paths, err := checkoutGit(ctx, source, nil, "--git-dir="+filepath.Join(checkout, ".git"),
		"--work-tree="+source, "ls-files", "--others", "--directory", "-z")
	if err != nil {
		return err
	}
	for _, name := range bytes.Split(paths, []byte{0}) {
		if len(name) == 0 {
			continue
		}
		rel := filepath.FromSlash(string(name))
		from, to := filepath.Join(source, rel), filepath.Join(checkout, rel)
		if _, err := os.Lstat(to); !os.IsNotExist(err) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := includeLocalFile(from, to); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func includeLocalFile(from, to string) error {
	info, err := os.Lstat(from)
	if err != nil {
		return err
	}
	switch {
	case info.IsDir():
		// Empty directories are often container volume mount points.
		dir, err := os.Open(from)
		if err != nil {
			return err
		}
		_, err = dir.Readdirnames(1)
		_ = dir.Close()
		if err == io.EOF {
			return os.Mkdir(to, 0o755)
		}
		return os.Symlink(from, to)
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(from)
		if err != nil {
			return err
		}
		return os.Symlink(target, to)
	case info.Mode().IsRegular():
		src, err := os.Open(from)
		if err != nil {
			return err
		}
		defer func() { _ = src.Close() }()
		dst, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
		if err != nil {
			return err
		}
		_, err = io.Copy(dst, src)
		closeErr := dst.Close()
		if err != nil {
			return err
		}
		return closeErr
	}
	return nil
}

// Propagate formatter edits as a patch, not by overwriting the user's files.
// `git apply` without --index leaves staging alone and refuses conflicting
// unstaged edits. Never copy unrelated changes or unstaged hook output back.
func syncHookEdits(ctx context.Context, checkout, source, before, after string) error {
	// An index-only removal (`git rm --cached`) must not delete a real file.
	// Similarly, an index-only update must not replace the working copy.
	unstaged, err := checkoutGit(ctx, checkout, nil, "diff", "--name-only", "-z", "--no-renames", "--")
	if err != nil {
		return err
	}
	dirty := make(map[string]bool)
	for _, name := range bytes.Split(unstaged, []byte{0}) {
		dirty[string(name)] = true
	}
	changed, err := checkoutGit(ctx, checkout, nil, "diff", "--name-status", "-z", "--no-renames", before, after, "--")
	if err != nil {
		return err
	}
	args := []string{"diff", "--binary", "--no-ext-diff", "--no-textconv", "--no-renames",
		"--src-prefix=a/", "--dst-prefix=b/", before, after, "--"}
	fields := strings.Split(string(changed), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		status, name := fields[i], fields[i+1]
		if status == "D" {
			if _, err := os.Lstat(filepath.Join(checkout, name)); !os.IsNotExist(err) {
				continue
			}
		}
		if !dirty[name] {
			args = append(args, ":(top,literal)"+name)
		}
	}
	if args[len(args)-1] == "--" {
		return nil
	}
	patch, err := checkoutGit(ctx, checkout, nil, args...)
	if err != nil || len(patch) == 0 {
		return err
	}
	_, err = checkoutGit(ctx, source, patch, "apply", "--whitespace=nowarn", "-")
	return err
}
