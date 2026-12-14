package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPluginKeyFromPath(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		path string
		key  pluginNameVersion
		ok   bool
	}{
		{
			name: "yaml",
			path: "plugins/bufbuild/connect-go/v1.0.0/buf.plugin.yaml",
			key:  pluginNameVersion{name: "bufbuild/connect-go", version: "v1.0.0"},
			ok:   true,
		},
		{
			name: "dockerfile",
			path: "plugins/grpc-ecosystem/grpc-gateway/v2.15.0/Dockerfile",
			ok:   false,
		},
		{
			name: "invalid_version",
			path: "plugins/bufbuild/connect-go/foo/buf.plugin.yaml",
			ok:   false,
		},
		{
			name: "outside_plugins_dir",
			path: "README.md",
			ok:   false,
		},
		{
			name: "empty",
			path: "",
			ok:   false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := pluginKeyFromPath(tc.path)
			assert.Equal(t, tc.ok, ok)
			if tc.ok {
				assert.Equal(t, tc.key, got)
			}
		})
	}
}

func TestKnownTagKeys(t *testing.T) {
	t.Parallel()
	knownKeys := map[pluginNameVersion]struct{}{
		{name: "protocolbuffers/python", version: "v37.0"}: {},
		{name: "protocolbuffers/python", version: "v36.2"}: {},
		{name: "connectrpc/go", version: "v2.2.0"}:         {},
	}
	tests := []struct {
		name       string
		pluginName string
		tags       []string
		keys       []pluginNameVersion
	}{
		{
			name:       "two_part_version",
			pluginName: "protocolbuffers/python",
			tags:       []string{"v37.0"},
			keys:       []pluginNameVersion{{name: "protocolbuffers/python", version: "v37.0"}},
		},
		{
			name:       "three_part_version",
			pluginName: "connectrpc/go",
			tags:       []string{"v2.2.0"},
			keys:       []pluginNameVersion{{name: "connectrpc/go", version: "v2.2.0"}},
		},
		{
			name:       "unknown_tags",
			pluginName: "connectrpc/go",
			tags:       []string{"latest", "v2", "v2.2", "v2.3.0"},
		},
		{
			name:       "version_of_other_plugin",
			pluginName: "connectrpc/go",
			tags:       []string{"v37.0"},
		},
		{
			name:       "mixed",
			pluginName: "protocolbuffers/python",
			tags:       []string{"latest", "v36.2"},
			keys:       []pluginNameVersion{{name: "protocolbuffers/python", version: "v36.2"}},
		},
		{
			name:       "untagged",
			pluginName: "protocolbuffers/python",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.keys, knownTagKeys(tc.pluginName, tc.tags, knownKeys))
		})
	}
}
