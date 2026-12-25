package platform

import (
	"encoding/base64"
	"reflect"
	"testing"
)

func TestParsePowerShellProfile(t *testing.T) {
	want := `C:\Users\张三\OneDrive\文档\WindowsPowerShell\Microsoft.PowerShell_profile.ps1`
	encoded := base64.StdEncoding.EncodeToString([]byte(want))
	path, policy, err := parsePowerShellProfile(encoded + " RemoteSigned\r\n")
	if err != nil || path != want || policy != "RemoteSigned" {
		t.Fatalf("parsePowerShellProfile() = %q, %q, %v", path, policy, err)
	}
	for _, output := range []string{"", encoded, "! RemoteSigned", " RemoteSigned", encoded + " a b"} {
		if _, _, err := parsePowerShellProfile(output); err == nil {
			t.Errorf("parsePowerShellProfile(%q) error = nil", output)
		}
	}
}

func TestPowerShellQueryEnvDropsParentSessionState(t *testing.T) {
	got := powerShellQueryEnv([]string{"PATH=/bin", "PSModulePath=x", "PSEXECUTIONPOLICYPREFERENCE=Bypass", "HOME=/h"})
	if want := []string{"PATH=/bin", "HOME=/h"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("powerShellQueryEnv() = %#v, want %#v", got, want)
	}
}
