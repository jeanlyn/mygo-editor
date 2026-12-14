package main

import "testing"

func TestDarkPalette(t *testing.T) {
	if !chromeTheme.Dark || chromeTheme.Text == chromeTheme.Background {
		t.Fatal("invalid dark theme")
	}
	if codeTheme.Background != chromeTheme.Background {
		t.Fatal("editor background mismatch")
	}
	if lightChromeTheme.Dark || lightChromeTheme.Text == lightChromeTheme.Background {
		t.Fatal("invalid light theme")
	}
	if lightCodeTheme.Background != lightChromeTheme.Background {
		t.Fatal("light editor background mismatch")
	}
}
