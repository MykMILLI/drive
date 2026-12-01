package fbhttp

import "testing"

func TestDriveManifest(t *testing.T) {
	m := driveManifest("", "", "")
	if m["name"] != "Drive" || m["start_url"] != "/" || m["scope"] != "/" || m["id"] != "/" || m["display"] != "standalone" {
		t.Fatalf("unexpected defaults: %v", m)
	}
	icons := m["icons"].([]any)
	if len(icons) != 2 {
		t.Fatalf("want 192 and 512 icons, got %d", len(icons))
	}
	first := icons[0].(map[string]any)
	if first["src"] != "/static/img/icons/android-chrome-192x192.png?v=millitop-brand-1" || first["sizes"] != "192x192" {
		t.Errorf("bad 192 icon: %v", first)
	}

	b := driveManifest("MILLITOP Drive", "#123456", "/files/")
	if b["name"] != "MILLITOP Drive" || b["theme_color"] != "#123456" || b["start_url"] != "/files/" {
		t.Errorf("branding/base URL not applied: %v", b)
	}
	if b["icons"].([]any)[1].(map[string]any)["src"] != "/files/static/img/icons/android-chrome-512x512.png?v=millitop-brand-1" {
		t.Errorf("icons must honour the base URL: %v", b["icons"])
	}
}
