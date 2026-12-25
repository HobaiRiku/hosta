package platform

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// PowerShellProfile describes how one installed PowerShell loads its profile.
// Err is set when the shell exists but could not be queried.
type PowerShellProfile struct {
	Shell           string
	Path            string
	ExecutionPolicy string
	Err             error
}

// The path is Base64 encoded because Windows PowerShell writes redirected
// output in the console code page, which would garble non-ASCII user names.
const powerShellProfileQuery = `$ErrorActionPreference = 'Stop'; ` +
	`[Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($PROFILE)) + ' ' + (Get-ExecutionPolicy)`

const powerShellQueryTimeout = 30 * time.Second

// PowerShellProfiles asks Windows PowerShell and PowerShell 7+ for their real
// profile paths, which follow a redirected Documents folder such as OneDrive.
func PowerShellProfiles(ctx context.Context) []PowerShellProfile {
	var profiles []PowerShellProfile
	for _, shell := range []string{"powershell", "pwsh"} {
		binary, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		profiles = append(profiles, queryPowerShellProfile(ctx, shell, binary))
	}
	return profiles
}

func queryPowerShellProfile(ctx context.Context, shell, binary string) PowerShellProfile {
	ctx, cancel := context.WithTimeout(ctx, powerShellQueryTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, binary, "-NoProfile", "-NonInteractive", "-Command", powerShellProfileQuery)
	command.Env = powerShellQueryEnv(os.Environ())
	output, err := command.Output()
	if err != nil {
		return PowerShellProfile{Shell: shell, Err: fmt.Errorf("query %s profile: %w", shell, err)}
	}
	path, policy, err := parsePowerShellProfile(string(output))
	if err != nil {
		return PowerShellProfile{Shell: shell, Err: fmt.Errorf("query %s profile: %w", shell, err)}
	}
	return PowerShellProfile{Shell: shell, Path: path, ExecutionPolicy: policy}
}

// powerShellQueryEnv drops variables inherited from a parent PowerShell that
// change the answer: a process-only execution policy, and a PowerShell 7 module
// path that stops Windows PowerShell from loading Get-ExecutionPolicy.
func powerShellQueryEnv(environ []string) []string {
	result := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(name, "PSExecutionPolicyPreference") || strings.EqualFold(name, "PSModulePath") {
			continue
		}
		result = append(result, entry)
	}
	return result
}

func parsePowerShellProfile(output string) (string, string, error) {
	fields := strings.Fields(output)
	if len(fields) != 2 {
		return "", "", fmt.Errorf("unexpected output %q", output)
	}
	path, err := base64.StdEncoding.DecodeString(fields[0])
	if err != nil {
		return "", "", fmt.Errorf("decode profile path: %w", err)
	}
	if len(path) == 0 {
		return "", "", fmt.Errorf("profile path is empty")
	}
	return string(path), fields[1], nil
}
