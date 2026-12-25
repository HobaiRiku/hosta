package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/HobaiRiku/hosta/internal/platform"
	"github.com/spf13/cobra"
)

const (
	powerShellCompletionName = ".hosta_completion_powershell.ps1"
	// Hosta v0.0.3 and earlier wrote a script without the .ps1 extension, which
	// PowerShell refuses to dot-source, and always used one fixed profile path.
	legacyPowerShellCompletionName = ".hosta_completion_powershell"
	legacyPowerShellSource         = `. "$HOME/` + legacyPowerShellCompletionName + `"`
	powerShellScriptHeader         = "# powershell completion for hosta "
)

// GetFolderPath matches os.UserHomeDir; $HOME in Windows PowerShell can point
// to a network home drive instead.
var powerShellStartupBlock = shellSourceBlock(
	"if (Test-Path (Join-Path ([Environment]::GetFolderPath('UserProfile')) '" + powerShellCompletionName + "')) {\n" +
		"  . (Join-Path ([Environment]::GetFolderPath('UserProfile')) '" + powerShellCompletionName + "')\n}",
)

// Under these policies PowerShell cannot run a profile and reports an error at
// every startup if one exists, so Hosta must not create it.
var profileBlockingPolicies = map[string]bool{"restricted": true, "allsigned": true}

type powerShellInstall struct {
	completionFile string
	updated        []string
	skipped        []string
}

func (result powerShellInstall) String() string {
	var output strings.Builder
	fmt.Fprintf(&output, "Installed powershell completion at %s\n", result.completionFile)
	for _, path := range result.updated {
		fmt.Fprintf(&output, "Updated %s\n", path)
	}
	for _, reason := range result.skipped {
		fmt.Fprintf(&output, "Skipped %s\n", reason)
	}
	return output.String()
}

func installPowerShellCompletion(root *cobra.Command, home string, profiles []platform.PowerShellProfile) (powerShellInstall, error) {
	result := powerShellInstall{completionFile: filepath.Join(home, powerShellCompletionName)}
	if len(profiles) == 0 {
		return result, errors.New("neither powershell nor pwsh was found on PATH; use --stdout to print the script")
	}
	for _, profile := range profiles {
		if reason := powerShellSkipReason(profile); reason != "" {
			result.skipped = append(result.skipped, reason)
			continue
		}
		result.updated = append(result.updated, profile.Path)
	}
	if len(result.updated) == 0 {
		return result, fmt.Errorf("powershell completion was not installed\n%s", strings.Join(result.skipped, "\n"))
	}

	var script bytes.Buffer
	if err := generateCompletion(root, &script, "powershell"); err != nil {
		return result, err
	}
	if err := os.WriteFile(result.completionFile, script.Bytes(), 0o644); err != nil {
		return result, fmt.Errorf("write completion script %s: %w", result.completionFile, err)
	}
	for _, path := range result.updated {
		if err := updateStartupFile(path, powerShellStartupBlock); err != nil {
			return result, err
		}
	}
	return result, removeLegacyPowerShellCompletion(home)
}

func powerShellSkipReason(profile platform.PowerShellProfile) string {
	if profile.Err != nil {
		return fmt.Sprintf("%s: %v", profile.Shell, profile.Err)
	}
	if !profileBlockingPolicies[strings.ToLower(profile.ExecutionPolicy)] {
		return ""
	}
	return fmt.Sprintf("%s: its execution policy (%s) blocks profile scripts; to allow them, run `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` in %s, then install completion again",
		profile.Shell, profile.ExecutionPolicy, profile.Shell)
}

// removeLegacyPowerShellCompletion cleans up what older versions left behind.
// It only touches the old Hosta block and a script that Hosta generated.
func removeLegacyPowerShellCompletion(home string) error {
	profile := filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
	if err := removeLegacyPowerShellBlock(profile); err != nil {
		return err
	}
	script := filepath.Join(home, legacyPowerShellCompletionName)
	data, err := os.ReadFile(script)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read old completion script %s: %w", script, err)
	}
	if !bytes.HasPrefix(data, []byte(powerShellScriptHeader)) {
		return nil
	}
	if err := os.Remove(script); err != nil {
		return fmt.Errorf("remove old completion script: %w", err)
	}
	return nil
}

func removeLegacyPowerShellBlock(path string) error {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read old PowerShell profile %s: %w", path, err)
	}
	content := string(data)
	remaining := removeCompletionBlock(content)
	if remaining == content || !strings.Contains(content, legacyPowerShellSource) || strings.Contains(remaining, legacyPowerShellSource) {
		return nil
	}
	if strings.TrimSpace(remaining) == "" {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove old PowerShell profile: %w", err)
		}
		return nil
	}
	if err := os.WriteFile(path, []byte(remaining), 0o644); err != nil {
		return fmt.Errorf("update old PowerShell profile %s: %w", path, err)
	}
	return nil
}
