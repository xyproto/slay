package slay

import (
	"slices"
	"testing"
)

func TestDetectBrimProject(t *testing.T) {
	withTempDir(t)
	writeFile(t, "main.b", "#include <stdio.h>\nint main(void) {\n    return 0;\n}\n")
	writeFile(t, "util.b", "int twice(int x) { return x * 2; }\n")
	writeFile(t, "helper.c", "int half(int x) { return x / 2; }\n")
	writeFile(t, "other.cpp", "int third(int x) { return x / 3; }\n")
	p := detectProject()
	if p.MainSource != "main.b" || !p.IsBrim || !p.IsC {
		t.Fatalf("main=%q brim=%v c=%v", p.MainSource, p.IsBrim, p.IsC)
	}
	slices.Sort(p.DepSources)
	if !slices.Equal(p.DepSources, []string{"helper.c", "util.b"}) {
		t.Errorf("deps = %v", p.DepSources)
	}
	if f := assembleFlags(p, BuildOptions{}); f.Std != "" {
		t.Errorf("std = %q", f.Std)
	}
}

func TestCProjectSkipsBrimSources(t *testing.T) {
	withTempDir(t)
	writeFile(t, "main.c", "int main(void) {\n    return 0;\n}\n")
	writeFile(t, "util.b", "int twice(int x) { return x * 2; }\n")
	p := detectProject()
	if p.MainSource != "main.c" || p.IsBrim {
		t.Fatalf("main=%q brim=%v", p.MainSource, p.IsBrim)
	}
	if len(p.DepSources) != 0 {
		t.Errorf("deps = %v", p.DepSources)
	}
}

func TestBrimFlags(t *testing.T) {
	got := brimFlags([]string{"-O2", "-Wall", "-I/usr/include/SDL3", "-isystem/opt/inc", "-D_REENTRANT", "-pthread", "-fPIC", "-lSDL3", "-Wl,--as-needed", "-b"})
	want := []string{"-I/usr/include/SDL3", "-I/opt/inc", "-D_REENTRANT", "-pthread", "-lSDL3", "-Wl,--as-needed", "-b"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBrimProjectDoesNotDeferToMakefile(t *testing.T) {
	if shouldDeferToMakefile(Project{IsBrim: true}, BuildOptions{}) {
		t.Error("Brim projects should be built with brim instead of the Makefile")
	}
	if !shouldDeferToMakefile(Project{IsC: true}, BuildOptions{}) {
		t.Error("plain C projects should still defer to the Makefile")
	}
	if shouldDeferToMakefile(Project{IsC: true}, BuildOptions{Watcom: true}) {
		t.Error("Watcom builds should not defer to the Makefile")
	}
	if shouldDeferToMakefile(Project{IsC: true, HasWatcom: true}, BuildOptions{}) {
		t.Error("Watcom-style Makefiles should not defer to the Makefile")
	}
	if shouldDeferToMakefile(Project{IsC: true}, BuildOptions{Win64: true}) {
		t.Error("win64 builds should not defer to the Makefile")
	}
}
