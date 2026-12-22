package vcpkg

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/require"

	"github.com/anchore/syft/syft/pkg"
)

// ports commonly depend on themselves to enable features (e.g. libssh2 -> libssh2[openssl]), so a lookup that
// misses an already resolved port recurses forever
const selfDependentPort = `{
  "name": "selfdep",
  "version": "1.0.0",
  "dependencies": [{"name": "selfdep", "default-features": false, "features": ["ssl"]}],
  "features": {"ssl": {"description": "TLS support"}}
}`

func TestResolver_FindManifests_selfDependentPort(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T) (registry *pkg.VcpkgRegistryEntry, baseline string)
		overrides []vcpkgOverrideEntry
	}{
		{
			name:  "builtin default registry",
			setup: builtinRegistry,
		},
		{
			name:  "filesystem default registry",
			setup: filesystemRegistry,
		},
		{
			name:      "overridden version",
			setup:     filesystemRegistry,
			overrides: []vcpkgOverrideEntry{{Name: "selfdep", Version: "1.0.0"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg, baseline := tt.setup(t)
			r := NewResolver(context.Background(), &Config{DefaultRegistry: reg}, false)

			nodes, err := r.FindManifests("selfdep", true, baseline, tt.overrides, nil)
			require.NoError(t, err)

			// the port itself, and the edge back to the same resolved manifest
			require.Len(t, nodes, 2)
			require.Equal(t, "selfdep", nodes[0].Child.Vcpkg.Name)
			require.Same(t, nodes[0].Child, nodes[1].Child)
		})
	}
}

func builtinRegistry(t *testing.T) (*pkg.VcpkgRegistryEntry, string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "ports", "selfdep", "vcpkg.json"), selfDependentPort)

	repo, err := git.PlainInit(root, false)
	require.NoError(t, err)
	wt, err := repo.Worktree()
	require.NoError(t, err)
	_, err = wt.Add("ports")
	require.NoError(t, err)
	commit, err := wt.Commit("add port", &git.CommitOptions{
		Author: &object.Signature{Name: "test", Email: "test@example.com", When: time.Unix(0, 0)},
	})
	require.NoError(t, err)

	t.Setenv("VCPKG_ROOT", root)
	return &pkg.VcpkgRegistryEntry{Kind: pkg.Builtin, Baseline: commit.String()}, commit.String()
}

func filesystemRegistry(t *testing.T) (*pkg.VcpkgRegistryEntry, string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "ports", "selfdep", "vcpkg.json"), selfDependentPort)
	writeFile(t, filepath.Join(root, "versions", "baseline.json"), `{"default": {"selfdep": {"baseline": "1.0.0", "port-version": 0}}}`)
	writeFile(t, filepath.Join(root, "versions", "s-", "selfdep.json"), `{"versions": [{"version": "1.0.0", "path": "$/ports/selfdep"}]}`)
	return &pkg.VcpkgRegistryEntry{Kind: pkg.FileSystem, Path: root}, ""
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}
