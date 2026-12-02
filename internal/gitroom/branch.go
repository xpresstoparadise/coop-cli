package gitroom

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Branch mode (issue #16): the room lives on its own branch coop/<slug> of
// origin and is never checked out. Its files are kept in a cache under
// .coop/git/<slug>/ (git-ignored); commits are built with plumbing and a
// temporary index, so the user's working tree, index and current branch
// are never touched — unlike --remote, which commits on the current branch
// and pulls with rebase.

func (r *Room) branchName() string  { return "coop/" + r.opt.Slug }
func (r *Room) remoteRef() string   { return "refs/heads/" + r.branchName() }
func (r *Room) trackingRef() string { return "refs/coop/remote/" + r.opt.Slug }
func (r *Room) cacheRoot() string   { return filepath.Join(r.opt.Root, ".coop", "git", r.opt.Slug) }

var errNoBranch = errors.New("no such branch")

// fetchBranch updates the tracking ref from origin.
func (r *Room) fetchBranch(ctx context.Context) error {
	_, err := r.git(ctx, "fetch", "--quiet", "origin", "+"+r.remoteRef()+":"+r.trackingRef())
	if err != nil && strings.Contains(err.Error(), "couldn't find remote ref") {
		return fmt.Errorf("%w: %s on origin", errNoBranch, r.branchName())
	}
	return err
}

// materialize replaces the cached room with the tree of the tracking ref.
func (r *Room) materialize(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "git", "archive", "--format=tar", r.trackingRef(), "coop/"+r.opt.Slug)
	cmd.Dir = r.opt.Root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("git archive: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	tmp := r.cacheRoot() + ".new"
	os.RemoveAll(tmp)
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || strings.Contains(h.Name, "..") {
			continue
		}
		p := filepath.Join(tmp, filepath.FromSlash(h.Name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, body, 0o644); err != nil {
			return err
		}
	}
	old := filepath.Join(r.cacheRoot(), "coop")
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if err := os.MkdirAll(r.cacheRoot(), 0o700); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(tmp, "coop"), old); err != nil {
		return err
	}
	return os.RemoveAll(tmp)
}

func (r *Room) syncBranch(ctx context.Context) error {
	if err := r.fetchBranch(ctx); err != nil {
		return err
	}
	return r.materialize(ctx)
}

// commitBranch commits paths (files in the cache) on top of the tracking
// ref (or as the first commit) and pushes the commit to the branch.
func (r *Room) commitBranch(ctx context.Context, paths []string, msg string, first bool) error {
	index := r.cacheRoot() + ".index"
	defer os.Remove(index)
	env := []string{"GIT_INDEX_FILE=" + index}
	if first {
		if _, err := r.gitEnv(ctx, env, "read-tree", "--empty"); err != nil {
			return err
		}
	} else if _, err := r.gitEnv(ctx, env, "read-tree", r.trackingRef()); err != nil {
		return err
	}
	for _, p := range paths {
		rel, err := filepath.Rel(r.cacheRoot(), p)
		if err != nil {
			return err
		}
		blob, err := r.git(ctx, "hash-object", "-w", "--", p)
		if err != nil {
			return err
		}
		if _, err := r.gitEnv(ctx, env, "update-index", "--add", "--cacheinfo",
			"100644,"+strings.TrimSpace(blob)+","+filepath.ToSlash(rel)); err != nil {
			return err
		}
	}
	tree, err := r.gitEnv(ctx, env, "write-tree")
	if err != nil {
		return err
	}
	args := []string{"commit-tree", strings.TrimSpace(tree), "-m", msg}
	if !first {
		args = append(args, "-p", r.trackingRef())
	}
	commit, err := r.git(ctx, args...)
	if err != nil {
		return err
	}
	commit = strings.TrimSpace(commit)
	if _, err := r.git(ctx, "push", "--quiet", "origin", commit+":"+r.remoteRef()); err != nil {
		if strings.Contains(err.Error(), "rejected") || strings.Contains(err.Error(), "fetch first") ||
			strings.Contains(err.Error(), "non-fast-forward") || strings.Contains(err.Error(), "already exists") {
			return fmt.Errorf("%w: %v", errPushRejected, err)
		}
		return err
	}
	_, err = r.git(ctx, "update-ref", r.trackingRef(), commit)
	return err
}

func (r *Room) gitEnv(ctx context.Context, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.opt.Root
	cmd.Env = append(os.Environ(), env...)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out.String(), nil
}

// BranchRooms lists the room branches (coop/*) on origin.
func BranchRooms(ctx context.Context, root string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--heads", "origin", "refs/heads/coop/*")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-remote origin: %v", err)
	}
	var rooms []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if _, ref, ok := strings.Cut(line, "\t"); ok {
			rooms = append(rooms, strings.TrimPrefix(ref, "refs/heads/coop/"))
		}
	}
	return rooms, nil
}
