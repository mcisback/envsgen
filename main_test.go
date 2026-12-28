package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binary string

// The CLI exits on errors, so tests run the real binary.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "envsgen-test")
	if err != nil {
		panic(err)
	}

	binary = filepath.Join(dir, "envsgen")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	writeFile(t, path, content)
	return path
}

func run(args ...string) (string, error) {
	out, err := exec.Command(binary, args...).CombinedOutput()
	return string(out), err
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()
	out, err := run(args...)
	if err != nil {
		t.Fatalf("envsgen %v failed: %v\n%s", args, err, out)
	}
	return out
}

func TestNumbersAreExact(t *testing.T) {
	numbers := []struct{ toml, want string }{
		{"8000", "8000"},
		{"-5", "-5"},
		{"1000000", "1000000"},
		{"12312322", "12312322"},
		{"9223372036854775807", "9223372036854775807"},
		{"1.05", "1.05"},
		{"10.0", "10"},
		{"10.01", "10.01"},
		{"0.5", "0.5"},
		{"3.14159265", "3.14159265"},
		{"0.0000001", "0.0000001"},
		{"2500000.5", "2500000.5"},
	}

	for _, n := range numbers {
		config := writeConfig(t, "[a]\nN = "+n.toml+"\n[ref]\nN = \"${a.N}\"\n[arr]\nN = ["+n.toml+"]\n")

		for section, want := range map[string]string{
			"a": "N=" + n.want + "\n", "ref": "N=" + n.want + "\n", "arr": "N=[" + n.want + "]\n",
		} {
			if got := mustRun(t, config, section); got != want {
				t.Errorf("%s in [%s]: got %q, want %q", n.toml, section, got, want)
			}
		}
	}
}

func TestArrayNumbersStayNumbers(t *testing.T) {
	config := writeConfig(t, "[a]\nPORTS = [80, 12312322]\n")

	if got, want := mustRun(t, config, "a", "--yaml"), "PORTS:\n  - 80\n  - 12312322\n"; got != want {
		t.Errorf("yaml: got %q, want %q", got, want)
	}

	if got, want := mustRun(t, config, "a", "--json"), "{\n  \"PORTS\": [\n    80,\n    12312322\n  ]\n}\n"; got != want {
		t.Errorf("json: got %q, want %q", got, want)
	}
}

func TestFailedRunKeepsOutputFile(t *testing.T) {
	config := writeConfig(t, "[a]\nX = \"${nope.X}\"\n[c]\nX = \"y\"\n")
	out := filepath.Join(t.TempDir(), "out")

	for _, args := range [][]string{{"a"}, {"missing"}, {"c", "--caddy"}} {
		writeFile(t, out, "KEEP")

		if output, err := run(append(append([]string{config}, args...), "-o", out)...); err == nil {
			t.Errorf("%v: expected a failure, got %q", args, output)
		}

		if got := readFile(t, out); got != "KEEP" {
			t.Errorf("%v: output file was changed to %q", args, got)
		}
	}
}

func TestOutputReplacesLongerFile(t *testing.T) {
	config := writeConfig(t, "[a]\nX = \"y\"\n")
	out := filepath.Join(t.TempDir(), "out")
	writeFile(t, out, strings.Repeat("old\n", 100))

	mustRun(t, config, "a", "-o", out)

	if got := readFile(t, out); got != "X=y\n" {
		t.Errorf("got %q", got)
	}
}

func TestOutputRefusesSourceFiles(t *testing.T) {
	dir := t.TempDir()
	config, shared, link := filepath.Join(dir, "config.toml"), filepath.Join(dir, "shared.toml"), filepath.Join(dir, "link")
	writeFile(t, config, "#!import shared\n[a]\nX = \"y\"\n")
	writeFile(t, shared, "[shared]\nK = \"v\"\n")
	if err := os.Symlink(config, link); err != nil {
		t.Fatal(err)
	}

	for _, target := range []string{config, shared, link} {
		before := readFile(t, target)

		if _, err := run(config, "a", "-o", target); err == nil {
			t.Errorf("%s: expected a failure", target)
		}

		if readFile(t, target) != before {
			t.Errorf("%s was overwritten", target)
		}
	}
}

func TestEnvVariables(t *testing.T) {
	config := writeConfig(t, "[a]\nX = \"${envs.ENVSGEN_TEST_VAR}\"\n")
	os.Unsetenv("ENVSGEN_TEST_VAR")

	if out, err := run(config, "a"); err == nil || !strings.Contains(out, "'ENVSGEN_TEST_VAR' is not set") {
		t.Errorf("unset: expected an error, got %v %q", err, out)
	}

	if got := mustRun(t, config, "a", "-iv"); got != "X=${envs.ENVSGEN_TEST_VAR}\n" {
		t.Errorf("unset with -iv: got %q", got)
	}

	for _, value := range []string{"", "secret"} {
		t.Setenv("ENVSGEN_TEST_VAR", value)
		if got := mustRun(t, config, "a"); got != "X="+value+"\n" {
			t.Errorf("set to %q: got %q", value, got)
		}
	}
}

func TestBashValuesSurviveSourcing(t *testing.T) {
	value := "a\"b $HOME $(echo pwned) `echo pwned` c\\d \\$x 'q' !\nline2"
	t.Setenv("ENVSGEN_TEST_VAR", value)
	config := writeConfig(t, "[a]\nx = \"${envs.ENVSGEN_TEST_VAR}\"\narr = [\"$(echo pwned)\"]\n[a.b]\nx = \"${envs.ENVSGEN_TEST_VAR}\"\n")
	script := filepath.Join(t.TempDir(), "env.sh")

	for flag, names := range map[string][2]string{"--bash": {"x", "arr"}, "--expand": {"B__X", "ARR"}} {
		mustRun(t, config, "a", "--bash", flag, "-o", script)

		out, err := exec.Command("bash", "-c", `source "$1"; printf '%s|%s' "${!2}" "${!3}"`, "_", script, names[0], names[1]).CombinedOutput()
		if err != nil {
			t.Fatalf("sourcing failed: %v\n%s", err, out)
		}

		if string(out) != value+"|[$(echo pwned)]" {
			t.Errorf("%s: got %q, want %q", flag, out, value)
		}
	}
}
