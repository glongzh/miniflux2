// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package static // import "miniflux.app/v2/internal/ui/static"

import (
	"bytes"
	"testing"
)

func TestGenerateBundles(t *testing.T) {
	if err := GenerateBinaryBundles(); err != nil {
		t.Fatalf("GenerateBinaryBundles failed: %v", err)
	}
	if _, ok := BinaryBundles["sprite.svg"]; !ok {
		t.Fatalf("expected sprite.svg in BinaryBundles")
	}

	if err := GenerateStylesheetsBundles(); err != nil {
		t.Fatalf("GenerateStylesheetsBundles failed: %v", err)
	}
	expectedThemes := []string{
		"light_serif.css",
		"light_sans_serif.css",
		"dark_serif.css",
		"dark_sans_serif.css",
		"system_serif.css",
		"system_sans_serif.css",
	}
	for _, theme := range expectedThemes {
		bundle, ok := StylesheetBundles[theme]
		if !ok || len(bundle.Data) == 0 {
			t.Fatalf("missing or empty stylesheet bundle %q", theme)
		}
		for _, token := range [][]byte{
			[]byte("@layer"),
			[]byte("#faf3e0"),
			[]byte("@starting-style"),
			[]byte("animation-timeline"),
			[]byte("forced-colors"),
		} {
			if !bytes.Contains(bytes.ToLower(bundle.Data), token) {
				t.Errorf("stylesheet bundle %q missing expected token %q", theme, token)
			}
		}
	}

	if err := GenerateJavascriptBundles(true); err != nil {
		t.Fatalf("GenerateJavascriptBundles failed: %v", err)
	}
	for _, jsFile := range []string{"app.js", "service-worker.js"} {
		bundle, ok := JavascriptBundles[jsFile]
		if !ok || len(bundle.Data) == 0 {
			t.Fatalf("missing or empty javascript bundle %q", jsFile)
		}
	}
}
