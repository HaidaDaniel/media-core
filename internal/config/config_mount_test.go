package config

import "testing"

func TestLibraryMountConfiguration(t *testing.T) {
	root := t.TempDir()
	state := t.TempDir()
	env := map[string]string{"MEDIA_CORE_LIBRARY_EXPECTED_ROOT": root}
	opts := Options{StateDir: state, LibraryRoot: root, Env: env}
	if _, err := Resolve(opts); err == nil {
		t.Fatal("partial guard accepted")
	}
	env["MEDIA_CORE_LIBRARY_IDENTITY"] = "1:2"
	if cfg, err := Resolve(opts); err != nil || cfg.LibraryIdentity != "1:2" {
		t.Fatalf("guard configuration: %v %v", cfg, err)
	}
	opts.LibraryRoot = t.TempDir()
	if _, err := Resolve(opts); err == nil {
		t.Fatal("overridden root accepted")
	}
	delete(env, "MEDIA_CORE_LIBRARY_EXPECTED_ROOT")
	if _, err := Resolve(opts); err == nil {
		t.Fatal("identity without expected root accepted")
	}
	opts.LibraryRoot = ""
	if cfg, err := Resolve(opts); err != nil || cfg.LibraryIdentity != "" {
		t.Fatalf("catalog unavailable: %v %v", cfg, err)
	}
}
