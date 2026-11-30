package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/share"
)

func init() {
	Register(&Command{Name: "share push", Summary: "publica tu .bflow/ (lista blanca, sin secretos) en refs/bflow/<tú>: share push [--dry-run]",
		Run: runSharePush})
	Register(&Command{Name: "share pull", Summary: "trae el estado del equipo a .bflow/team/<persona>/: share pull",
		Run: runSharePull})
}

func runSharePush(c *Ctx) output.Envelope {
	ctx := context.Background()
	e, err := engineFor(c)
	if err != nil {
		return output.Fail("config", err)
	}
	if e.Git == nil {
		return output.Fail("no_git", errors.New("share necesita un repo git"))
	}
	red, err := share.NewRedactor(e.Cfg.Share.Redact)
	if err != nil {
		return output.Fail("config", err)
	}
	files, err := share.Collect(e.Store.Dir(), red, e.Cfg.Share.Exclude)
	if err != nil {
		return fail(err)
	}
	redacted, bytes := 0, 0
	for _, f := range files {
		redacted += f.Redacted
		bytes += len(f.Data)
	}
	slug := share.Slug(e.User)
	ref := share.RefPrefix + slug
	data := map[string]any{"ref": ref, "files": len(files), "bytes": bytes, "redacted": redacted}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %d archivos, %d KB, %d cosas tapadas", ref, len(files), bytes/1024, redacted)
	if c.DryRun {
		var list []string
		for _, f := range files {
			line := f.Path
			if f.Redacted > 0 {
				line += fmt.Sprintf(" (%d tapadas)", f.Redacted)
			}
			list = append(list, line)
		}
		data["list"] = list
		env := output.OK("share_dry_run", data, nil)
		env.Text = b.String() + " (dry-run: no se publicó)\n" + strings.Join(list, "\n")
		return env
	}
	g := share.Git{Dir: e.Cfg.StateDir(), Remote: e.Cfg.VCS.Remote}
	commit, err := g.Publish(ctx, slug, files, "bflow share "+time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fail(err)
	}
	data["commit"] = commit
	env := output.OK("shared", data, nil)
	env.Text = b.String() + "\npublicado: " + commit
	return env
}

func runSharePull(c *Ctx) output.Envelope {
	ctx := context.Background()
	e, err := engineFor(c)
	if err != nil {
		return output.Fail("config", err)
	}
	if e.Git == nil {
		return output.Fail("no_git", errors.New("share necesita un repo git"))
	}
	g := share.Git{Dir: e.Cfg.StateDir(), Remote: e.Cfg.VCS.Remote}
	dest := filepath.Join(e.Store.Dir(), share.TeamDir)
	got, err := g.Pull(ctx, share.Slug(e.User), dest)
	if err != nil {
		return fail(err)
	}
	sort.Strings(got)
	env := output.OK("team", map[string]any{"dir": dest, "people": got}, nil)
	env.Text = fmt.Sprintf("%d personas en %s: %s", len(got), dest, strings.Join(got, ", "))
	if len(got) == 0 {
		env.Text = "nadie más ha publicado todavía (bflow share push)"
	}
	return env
}
