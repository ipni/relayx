package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ipni/relayx"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

// testImportOption runs importOption on the import flags parsed from args
func testImportOption(t *testing.T, args ...string) (relayx.ServerOption, error) {
	var (
		opt relayx.ServerOption
		err error
	)
	app := &cli.App{
		Flags: importFlags,
		Action: func(cctx *cli.Context) error {
			opt, err = importOption(cctx)
			return nil
		},
	}
	require.NoError(t, app.Run(append([]string{"relayx"}, args...)))
	return opt, err
}

func TestImportOption(t *testing.T) {
	dir := t.TempDir()
	token := filepath.Join(dir, "token")
	require.NoError(t, os.WriteFile(token, []byte(" secret\n"), 0o600))
	empty := filepath.Join(dir, "empty")
	require.NoError(t, os.WriteFile(empty, []byte(" \n"), 0o600))

	for _, tc := range []struct {
		name string
		args []string
		err  string
	}{
		{"off", nil, ""},
		{"on", []string{"--importListen", "127.0.0.1:0", "--importTokenFile", token, "--importPartBytes", "1024"}, ""},
		{"token file without listen", []string{"--importTokenFile", token}, "importTokenFile is set"},
		{"part bytes without listen", []string{"--importPartBytes", "1024"}, "importPartBytes is set"},
		{"no token file", []string{"--importListen", "127.0.0.1:0"}, "required"},
		{"missing token file", []string{"--importListen", "127.0.0.1:0", "--importTokenFile", filepath.Join(dir, "missing")}, "failed to read"},
		{"empty token file", []string{"--importListen", "127.0.0.1:0", "--importTokenFile", empty}, "is empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opt, err := testImportOption(t, tc.args...)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, opt)
		})
	}
}
