package cli

import (
	"slices"
	"testing"

	"github.com/krostar/test"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

func Test_storeTargetToArg(t *testing.T) {
	for name, tt := range map[string]struct {
		target *nix.StoreTarget
		want   string
	}{
		"raw url is used verbatim": {
			target: &nix.StoreTarget{URL: "s3://bucket"},
			want:   "s3://bucket",
		},
		"raw url wins over ssh fields": {
			target: &nix.StoreTarget{URL: "file:///var/cache", Hostname: "ignored"},
			want:   "file:///var/cache",
		},
		"hostname only defaults to ssh-ng": {
			target: &nix.StoreTarget{Hostname: "host"},
			want:   "ssh-ng://host",
		},
		"legacy protocol uses ssh": {
			target: &nix.StoreTarget{Hostname: "host", UseLegacyProtocol: true},
			want:   "ssh://host",
		},
		"user is prefixed": {
			target: &nix.StoreTarget{User: "alice", Hostname: "host"},
			want:   "ssh-ng://alice@host",
		},
		"all params assemble in order": {
			target: &nix.StoreTarget{
				User:           "alice",
				Hostname:       "host",
				KeyPath:        "/key",
				RemoteProgram:  "/bin/nix",
				MaxConnections: 4,
				Compress:       func() *bool { b := true; return &b }(),
				Trusted:        func() *bool { b := false; return &b }(),
			},
			want: "ssh-ng://alice@host?ssh-key=/key&remote-program=/bin/nix&max-connections=4&compress=true&trusted=false",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := storeTargetToArg(tt.target)
			test.Assert(t, got == tt.want, "got %q, want %q", got, tt.want)
		})
	}
}

func Test_installableToArgs(t *testing.T) {
	for name, tt := range map[string]struct {
		installables []nix.Installable
		want         []string
		wantErr      bool
	}{
		"flake output has no flag": {
			installables: []nix.Installable{nix.InstallableFlakeOutput("nixpkgs#hello")},
			want:         []string{"nixpkgs#hello"},
		},
		"store path has no flag": {
			installables: []nix.Installable{nix.InstallableStorePath("/nix/store/abc-hello")},
			want:         []string{"/nix/store/abc-hello"},
		},
		"file installable gets --file": {
			installables: []nix.Installable{nix.InstallableFile("./default.nix")},
			want:         []string{"--file", "./default.nix"},
		},
		"expression installable gets --expr": {
			installables: []nix.Installable{nix.InstallableExpression("1 + 1")},
			want:         []string{"--expr", "1 + 1"},
		},
		"multiple flake outputs are allowed": {
			installables: []nix.Installable{nix.InstallableFlakeOutput("a#x"), nix.InstallableFlakeOutput("b#y")},
			want:         []string{"a#x", "b#y"},
		},
		"file combined with another is rejected": {
			installables: []nix.Installable{nix.InstallableFile("./default.nix"), nix.InstallableStorePath("/nix/store/abc")},
			wantErr:      true,
		},
		"expression combined with another is rejected": {
			installables: []nix.Installable{nix.InstallableExpression("1"), nix.InstallableStorePath("/nix/store/abc")},
			wantErr:      true,
		},
		"no installables yields empty args": {
			installables: nil,
			want:         []string{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := installableToArgs(tt.installables...)

			if tt.wantErr {
				test.Assert(t, err != nil, "expected an error, got nil")
				return
			}

			test.Require(t, err == nil, err)
			test.Assert(t, slices.Equal(got, tt.want), "got %v, want %v", got, tt.want)
		})
	}
}
