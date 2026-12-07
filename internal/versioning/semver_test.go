package versioning

import (
	"fmt"
	"log/slog"
	"testing"

	"github.com/blang/semver/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/apricote/releaser-pleaser/internal/commitparser"
	"github.com/apricote/releaser-pleaser/internal/git"
)

func TestSemVer_NextVersion(t *testing.T) {
	type args struct {
		releases        git.Releases
		versionBump     VersionBump
		nextVersionType NextVersionType
		prefix          VersionPrefix
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "simple bump (major)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MajorVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v2.0.0",
			wantErr: assert.NoError,
		},
		{
			name: "simple bump (minor)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v1.2.0",
			wantErr: assert.NoError,
		},
		{
			name: "simple bump (patch)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v1.1.2",
			wantErr: assert.NoError,
		},
		{
			name: "normal to prerelease  (major)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MajorVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v2.0.0-rc.0",
			wantErr: assert.NoError,
		},
		{
			name: "normal to prerelease  (minor)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v1.2.0-rc.0",
			wantErr: assert.NoError,
		},
		{
			name: "normal to prerelease  (patch)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v1.1.2-rc.0",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease bump (major)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v2.0.0-rc.0"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MajorVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v2.0.0-rc.1",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease bump (minor)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.2.0-rc.0"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v1.2.0-rc.1",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease bump (patch)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.2-rc.0"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v1.1.2-rc.1",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease different bump (major)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.2.0-rc.0"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MajorVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v2.0.0-rc.1",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease different bump (minor)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.2-rc.0"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v1.2.0-rc.1",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease to prerelease",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1-alpha.2"},
					Stable: &git.Tag{Name: "v1.1.0"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "v1.1.1-rc.0",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease to normal (explicit)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1-alpha.2"},
					Stable: &git.Tag{Name: "v1.1.0"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeNormal,
			},
			want:    "v1.1.1",
			wantErr: assert.NoError,
		},
		{
			name: "prerelease to normal (implicit)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1-alpha.2"},
					Stable: &git.Tag{Name: "v1.1.0"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v1.1.1",
			wantErr: assert.NoError,
		},
		{
			name: "nil tag (major)",
			args: args{
				releases: git.Releases{
					Latest: nil,
					Stable: nil,
				},
				versionBump:     MajorVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v1.0.0",
			wantErr: assert.NoError,
		},
		{
			name: "nil tag (minor)",
			args: args{
				releases: git.Releases{
					Latest: nil,
					Stable: nil,
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v0.1.0",
			wantErr: assert.NoError,
		},
		{
			name: "nil tag (patch)",
			args: args{
				releases: git.Releases{
					Latest: nil,
					Stable: nil,
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v0.0.1",
			wantErr: assert.NoError,
		},
		{
			name: "nil stable release (major)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1-rc.0"},
					Stable: nil,
				},
				versionBump:     MajorVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v2.0.0",
			wantErr: assert.NoError,
		},
		{
			name: "nil stable release (minor)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1-rc.0"},
					Stable: nil,
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "v1.2.0",
			wantErr: assert.NoError,
		},
		{
			name: "nil stable release (patch)",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1-rc.0"},
					Stable: nil,
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			// TODO: Is this actually correct our should it be v1.1.1?
			want:    "v1.1.2",
			wantErr: assert.NoError,
		},
		{
			name: "error on invalid tag semver",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "foodazzle"},
					Stable: &git.Tag{Name: "foodazzle"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "",
			wantErr: assert.Error,
		},
		{
			name: "error on invalid tag prerelease",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1-rc.foo"},
					Stable: &git.Tag{Name: "v1.1.1-rc.foo"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeRC,
			},
			want:    "",
			wantErr: assert.Error,
		},
		{
			name: "infers v prefix from stable tag",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixAuto,
			},
			want:    "v1.1.2",
			wantErr: assert.NoError,
		},
		{
			name: "infers bare prefix from stable tag",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "1.395.0"},
					Stable: &git.Tag{Name: "1.395.0"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixAuto,
			},
			want:    "1.395.1",
			wantErr: assert.NoError,
		},
		{
			name: "infers bare prefix for a prerelease",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "1.395.0"},
					Stable: &git.Tag{Name: "1.395.0"},
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeRC,
				prefix:          VersionPrefixAuto,
			},
			want:    "1.396.0-rc.0",
			wantErr: assert.NoError,
		},
		{
			name: "infers bare prefix from latest tag when there is no stable release",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "1.1.1-rc.0"},
					Stable: nil,
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixAuto,
			},
			want:    "1.1.2",
			wantErr: assert.NoError,
		},
		{
			name: "stable tag wins over latest tag for inference",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.2-rc.0"},
					Stable: &git.Tag{Name: "1.1.1"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixAuto,
			},
			want:    "1.1.2",
			wantErr: assert.NoError,
		},
		{
			name: "keeps v prefix when there is no prior tag",
			args: args{
				releases: git.Releases{
					Latest: nil,
					Stable: nil,
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixAuto,
			},
			want:    "v0.1.0",
			wantErr: assert.NoError,
		},
		{
			name: "explicit none prefix on a first release",
			args: args{
				releases: git.Releases{
					Latest: nil,
					Stable: nil,
				},
				versionBump:     MinorVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixNone,
			},
			want:    "0.1.0",
			wantErr: assert.NoError,
		},
		{
			name: "explicit none prefix overrides the tags",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixNone,
			},
			want:    "1.1.2",
			wantErr: assert.NoError,
		},
		{
			name: "explicit v prefix overrides the tags",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "1.1.1"},
					Stable: &git.Tag{Name: "1.1.1"},
				},
				versionBump:     PatchVersion,
				nextVersionType: NextVersionTypeUndefined,
				prefix:          VersionPrefixV,
			},
			want:    "v1.1.2",
			wantErr: assert.NoError,
		},
		{
			name: "error on invalid bump",
			args: args{
				releases: git.Releases{
					Latest: &git.Tag{Name: "v1.1.1"},
					Stable: &git.Tag{Name: "v1.1.1"},
				},

				versionBump:     UnknownVersion,
				nextVersionType: NextVersionTypeUndefined,
			},
			want:    "",
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SemVer(tt.args.prefix).NextVersion(tt.args.releases, tt.args.versionBump, tt.args.nextVersionType)
			if !tt.wantErr(t, err, fmt.Sprintf("SemVerNextVersion(Releases(%v, %v), %v, %v)", tt.args.releases.Latest, tt.args.releases.Stable, tt.args.versionBump, tt.args.nextVersionType)) {
				return
			}
			assert.Equalf(t, tt.want, got, "SemVerNextVersion(Releases(%v, %v), %v, %v)", tt.args.releases.Latest, tt.args.releases.Stable, tt.args.versionBump, tt.args.nextVersionType)
		})
	}
}

func TestVersionBumpFromCommits(t *testing.T) {
	tests := []struct {
		name            string
		analyzedCommits []commitparser.AnalyzedCommit
		want            VersionBump
	}{
		{
			name:            "no entries (unknown)",
			analyzedCommits: []commitparser.AnalyzedCommit{},
			want:            UnknownVersion,
		},
		{
			name:            "neutral conventional type (patch)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: "docs"}},
			want:            PatchVersion,
		},
		{
			name:            "chore only (patch)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: "chore"}, {Type: "ci"}},
			want:            PatchVersion,
		},
		{
			name:            "other only (patch)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: commitparser.TypeOther}},
			want:            PatchVersion,
		},
		{
			name:            "breaking other (major)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: commitparser.TypeOther, BreakingChange: true}},
			want:            MajorVersion,
		},
		{
			name:            "single breaking (major)",
			analyzedCommits: []commitparser.AnalyzedCommit{{BreakingChange: true}},
			want:            MajorVersion,
		},
		{
			name:            "single feat (minor)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: "feat"}},
			want:            MinorVersion,
		},
		{
			name:            "single fix (patch)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: "fix"}},
			want:            PatchVersion,
		},
		{
			name:            "multiple entries (major)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: "fix"}, {BreakingChange: true}},
			want:            MajorVersion,
		},
		{
			name:            "multiple entries (minor)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: "fix"}, {Type: "feat"}},
			want:            MinorVersion,
		},
		{
			name:            "multiple entries (patch)",
			analyzedCommits: []commitparser.AnalyzedCommit{{Type: "docs"}, {Type: "fix"}},
			want:            PatchVersion,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, BumpFromCommits(tt.analyzedCommits), "BumpFromCommits(%v)", tt.analyzedCommits)
		})
	}
}

func TestSemVer_IsPrerelease(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    bool
	}{
		{
			name:    "empty string",
			version: "",
			want:    false,
		},
		{
			name:    "stable version",
			version: "v1.0.0",
			want:    false,
		},
		{
			name:    "pre-release version",
			version: "v1.0.0-rc.1+foo",
			want:    true,
		},
		{
			name:    "invalid version",
			version: "ajfkdafjdsfj",
			want:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, SemVer(VersionPrefixAuto).IsPrerelease(tt.version), "IsSemverPrerelease(%v)", tt.version)
		})
	}
}

func TestSemVerWithPrereleaseID_NextVersion(t *testing.T) {
	tests := []struct {
		name            string
		prefix          VersionPrefix
		releases        git.Releases
		versionBump     VersionBump
		nextVersionType NextVersionType
		want            string
		wantErr         assert.ErrorAssertionFunc
	}{
		{
			name: "first prerelease after stable",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v1.2.0"},
				Stable: &git.Tag{Name: "v1.2.0"},
			},
			versionBump: MinorVersion,
			want:        "v1.3.0-staging.0",
			wantErr:     assert.NoError,
		},
		{
			name: "next prerelease",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v1.3.0-staging.0"},
				Stable: &git.Tag{Name: "v1.2.0"},
			},
			versionBump: MinorVersion,
			want:        "v1.3.0-staging.1",
			wantErr:     assert.NoError,
		},
		{
			name: "ignores next version type",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v1.3.0-staging.1"},
				Stable: &git.Tag{Name: "v1.2.0"},
			},
			versionBump:     MinorVersion,
			nextVersionType: NextVersionTypeNormal,
			want:            "v1.3.0-staging.2",
			wantErr:         assert.NoError,
		},
		{
			name: "counter restarts when the version changes",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v1.3.0-staging.1"},
				Stable: &git.Tag{Name: "v1.2.0"},
			},
			versionBump: MajorVersion,
			want:        "v2.0.0-staging.0",
			wantErr:     assert.NoError,
		},
		{
			name: "only previous prerelease",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v0.1.0-staging.0"},
			},
			versionBump: MinorVersion,
			want:        "v0.1.0-staging.1",
			wantErr:     assert.NoError,
		},
		{
			name:        "no previous releases",
			releases:    git.Releases{},
			versionBump: PatchVersion,
			want:        "v0.0.1-staging.0",
			wantErr:     assert.NoError,
		},
		{
			name:   "auto prefix keeps a repository without v prefix",
			prefix: VersionPrefixAuto,
			releases: git.Releases{
				Latest: &git.Tag{Name: "1.2.0-staging.0"},
				Stable: &git.Tag{Name: "1.1.0"},
			},
			versionBump: MinorVersion,
			want:        "1.2.0-staging.1",
			wantErr:     assert.NoError,
		},
		{
			name:   "no prefix",
			prefix: VersionPrefixNone,
			releases: git.Releases{
				Latest: &git.Tag{Name: "v1.1.0"},
				Stable: &git.Tag{Name: "v1.1.0"},
			},
			versionBump: MinorVersion,
			want:        "1.2.0-staging.0",
			wantErr:     assert.NoError,
		},
		{
			name:   "v prefix",
			prefix: VersionPrefixV,
			releases: git.Releases{
				Latest: &git.Tag{Name: "1.2.0-staging.0"},
				Stable: &git.Tag{Name: "1.1.0"},
			},
			versionBump: MinorVersion,
			want:        "v1.2.0-staging.1",
			wantErr:     assert.NoError,
		},
		{
			name: "latest pre-release above the stable anchor keeps counting",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v39.0.2-staging.0"},
				Stable: &git.Tag{Name: "v38.8.3"},
			},
			versionBump: MinorVersion,
			want:        "v39.0.2-staging.1",
			wantErr:     assert.NoError,
		},
		{
			name: "patch bump below the latest pre-release does not go backwards",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v39.0.2-staging.0"},
				Stable: &git.Tag{Name: "v38.8.3"},
			},
			versionBump: PatchVersion,
			want:        "v39.0.2-staging.1",
			wantErr:     assert.NoError,
		},
		{
			name: "bump above the latest pre-release restarts the counter",
			releases: git.Releases{
				Latest: &git.Tag{Name: "v38.9.0-staging.4"},
				Stable: &git.Tag{Name: "v38.8.3"},
			},
			versionBump: MajorVersion,
			want:        "v39.0.0-staging.0",
			wantErr:     assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SemVerWithPrereleaseID("staging", tt.prefix).NextVersion(tt.releases, tt.versionBump, tt.nextVersionType)
			if !tt.wantErr(t, err) {
				return
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIncludesTag(t *testing.T) {
	tests := []struct {
		name         string
		version      string
		prereleaseID string
		want         bool
	}{
		{name: "stable without id", version: "1.2.0", want: true},
		{name: "rc without id", version: "1.2.0-rc.0", want: true},
		{name: "beta without id", version: "1.2.0-beta.0", want: true},
		{name: "alpha without id", version: "1.2.0-alpha.0", want: true},
		{name: "other prerelease without id", version: "1.2.0-staging.0", want: false},
		{name: "stable with id", version: "1.2.0", prereleaseID: "staging", want: true},
		{name: "same prerelease id", version: "1.2.0-staging.0", prereleaseID: "staging", want: true},
		{name: "rc with id", version: "1.2.0-rc.0", prereleaseID: "staging", want: false},
		{name: "other prerelease id", version: "1.2.0-qa.0", prereleaseID: "staging", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, err := semver.Parse(tt.version)
			require.NoError(t, err)

			assert.Equal(t, tt.want, IncludesTag(version, tt.prereleaseID))
		})
	}
}

func TestValidatePrereleaseID(t *testing.T) {
	tests := []struct {
		id      string
		wantErr assert.ErrorAssertionFunc
	}{
		{id: "", wantErr: assert.NoError},
		{id: "staging", wantErr: assert.NoError},
		{id: "pre-prod", wantErr: assert.NoError},
		{id: "rc", wantErr: assert.Error},
		{id: "beta", wantErr: assert.Error},
		{id: "alpha", wantErr: assert.Error},
		{id: "123", wantErr: assert.Error},
		{id: "staging.1", wantErr: assert.Error},
		{id: "stag_ing", wantErr: assert.Error},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			tt.wantErr(t, ValidatePrereleaseID(tt.id))
		})
	}
}

func TestSemVer_NextVersion_IgnoresHigherPrereleaseWithoutID(t *testing.T) {
	// Without a pre-release identifier (the stable branch) the anchor stays the stable release, no matter how
	// high other tags are. This must stay as it was before pre-release identifiers learned to look at the latest tag.
	got, err := SemVer(VersionPrefixAuto).NextVersion(git.Releases{
		Latest: &git.Tag{Name: "v39.0.2-rc.0"},
		Stable: &git.Tag{Name: "v38.8.3"},
	}, MinorVersion, NextVersionTypeUndefined)
	require.NoError(t, err)
	assert.Equal(t, "v38.9.0", got)

	got, err = SemVer(VersionPrefixAuto).NextVersion(git.Releases{
		Latest: &git.Tag{Name: "v39.0.2-rc.0"},
		Stable: &git.Tag{Name: "v38.8.3"},
	}, PatchVersion, NextVersionTypeRC)
	require.NoError(t, err)
	assert.Equal(t, "v38.8.4-rc.1", got) // counter continues from the latest tag, as before
}

func tagsFromNames(names ...string) []git.Tag {
	tags := make([]git.Tag, 0, len(names))
	for i, name := range names {
		tags = append(tags, git.Tag{Hash: fmt.Sprintf("hash%d", i), Name: name})
	}

	return tags
}

func TestLatestReleasesByVersion(t *testing.T) {
	log := slog.New(slog.DiscardHandler)

	t.Run("stable tag updated last does not hide a higher pre-release", func(t *testing.T) {
		// The forge lists the most recently updated tag first: master released v38.8.1 after staging
		// released v38.9.0-staging.0.
		tags := tagsFromNames("v38.8.1", "v38.9.0-staging.0", "v38.8.0-staging.0", "v38.8.0", "v40.0.0-rc.0", "not-a-version")

		releases := LatestReleasesByVersion(t.Context(), log, tags, "staging")
		require.NotNil(t, releases.Latest)
		require.NotNil(t, releases.Stable)
		assert.Equal(t, "v38.9.0-staging.0", releases.Latest.Name)
		assert.Equal(t, "v38.8.1", releases.Stable.Name)
		assert.ElementsMatch(t, []string{"v38.8.1", "v38.9.0-staging.0", "v38.8.0-staging.0", "v38.8.0", "v40.0.0-rc.0", "not-a-version"}, releases.TagNames)

		got, err := SemVerWithPrereleaseID("staging", VersionPrefixAuto).NextVersion(releases, MinorVersion, NextVersionTypeUndefined)
		require.NoError(t, err)
		assert.Equal(t, "v38.9.0-staging.1", got)
	})

	t.Run("hand-made tags above the stable line", func(t *testing.T) {
		tags := tagsFromNames("v39.0.2-staging.0", "v39.0.1-staging.0", "v39.0.0-staging.0", "v38.8.3", "v38.9.0-staging.0")

		releases := LatestReleasesByVersion(t.Context(), log, tags, "staging")
		assert.Equal(t, "v39.0.2-staging.0", releases.Latest.Name)
		assert.Equal(t, "v38.8.3", releases.Stable.Name)

		got, err := SemVerWithPrereleaseID("staging", VersionPrefixAuto).NextVersion(releases, MinorVersion, NextVersionTypeUndefined)
		require.NoError(t, err)
		assert.Equal(t, "v39.0.2-staging.1", got)

		got, err = SemVerWithPrereleaseID("staging", VersionPrefixAuto).NextVersion(releases, PatchVersion, NextVersionTypeUndefined)
		require.NoError(t, err)
		assert.Equal(t, "v39.0.2-staging.1", got)
	})

	t.Run("stable version above all pre-releases is the latest", func(t *testing.T) {
		releases := LatestReleasesByVersion(t.Context(), log, tagsFromNames("v1.2.0-staging.3", "v1.2.0", "v1.1.0"), "staging")
		assert.Equal(t, "v1.2.0", releases.Latest.Name)
		assert.Same(t, releases.Latest, releases.Stable)
	})

	t.Run("no tags", func(t *testing.T) {
		releases := LatestReleasesByVersion(t.Context(), log, nil, "staging")
		assert.Nil(t, releases.Latest)
		assert.Nil(t, releases.Stable)
	})
}
