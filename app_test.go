package main

import (
	"testing"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func TestFitWindowHeight(t *testing.T) {
	cases := []struct {
		name         string
		screenHeight int
		want         int
	}{
		{"normal 1080p", 1080, windowHeight},
		{"enough room", 800, windowHeight},
		{"exact room", 728, windowHeight},
		{"short screen", 614, 550},
		{"smaller screen", 576, 512},
		{"very small screen", 512, windowMinHeight},
		{"unknown height", 0, windowHeight},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := fitWindowHeight(tc.screenHeight); got != tc.want {
				t.Fatalf("fitWindowHeight(%d) = %d, want %d", tc.screenHeight, got, tc.want)
			}
		})
	}
}

func TestCurrentScreen(t *testing.T) {
	primary := runtime.Screen{IsPrimary: true}
	secondary := runtime.Screen{}
	current := runtime.Screen{IsCurrent: true}

	got, ok := currentScreen(nil)
	if ok {
		t.Fatal("currentScreen(nil) should return false")
	}
	if got != (runtime.Screen{}) {
		t.Fatalf("currentScreen(nil) returned %+v", got)
	}

	if got, ok := currentScreen([]runtime.Screen{primary, secondary}); !ok || !got.IsPrimary {
		t.Fatalf("currentScreen should fall back to primary, got %+v (ok=%v)", got, ok)
	}
	if got, ok := currentScreen([]runtime.Screen{primary, current}); !ok || !got.IsCurrent {
		t.Fatalf("currentScreen should prefer the current screen, got %+v (ok=%v)", got, ok)
	}
	if got, ok := currentScreen([]runtime.Screen{secondary}); !ok || got != secondary {
		t.Fatalf("currentScreen should fall back to the first screen, got %+v (ok=%v)", got, ok)
	}
}
