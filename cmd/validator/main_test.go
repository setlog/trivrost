package main

import (
	"testing"

	"github.com/setlog/trivrost/pkg/launcher/config"
)

func TestCollectCommandURLs(t *testing.T) {
	deploymentConfig := &config.DeploymentConfig{Bundles: []config.BundleConfig{
		{HashDataConfig: config.HashDataConfig{BaseURL: "https://example.com/java"}, LocalDirectory: "java"},
	}}
	tests := []struct {
		name      string
		wantError bool
		wantURLs  int
	}{
		{"/usr/bin/osascript", false, 0},
		{"osascript", true, 0},
		{"java/bin/java", false, 1},
	}
	for _, tt := range tests {
		urlMap := make(map[string]checkDetails)
		rep := collectCommandURLs(urlMap, deploymentConfig, "darwin", "amd64", config.Command{Name: tt.name}, true)
		if gotError := rep != nil && rep.isError; gotError != tt.wantError {
			t.Errorf("%s: error = %v, want %v (%+v)", tt.name, gotError, tt.wantError, rep)
		}
		if len(urlMap) != tt.wantURLs {
			t.Errorf("%s: got %d URLs to check, want %d", tt.name, len(urlMap), tt.wantURLs)
		}
	}
}
