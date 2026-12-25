# Install or upgrade Hosta for the current user (no administrator rights needed):
#   irm https://raw.githubusercontent.com/HobaiRiku/hosta/main/install.ps1 | iex
# Supports Windows PowerShell 5.1 and PowerShell 7+.

# The child scope keeps these preferences out of the caller's session under `iex`.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # The progress bar makes 5.1 downloads very slow.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = @{ AMD64 = 'amd64'; ARM64 = 'arm64' }[$cpu]
    if (-not $arch) { throw "Hosta has no Windows build for '$cpu'." }

    $installDir = Join-Path $env:LOCALAPPDATA 'Programs\hosta'
    $temp = Join-Path ([IO.Path]::GetTempPath()) "hosta-$([Guid]::NewGuid())"
    New-Item -ItemType Directory -Path $temp | Out-Null
    try {
        $tag = (Invoke-RestMethod 'https://api.github.com/repos/HobaiRiku/hosta/releases/latest').tag_name
        $asset = "hosta_$($tag.TrimStart('v'))_windows_$arch.zip"
        $base = "https://github.com/HobaiRiku/hosta/releases/download/$tag"
        $zip = Join-Path $temp $asset
        $sums = Join-Path $temp 'SHA256SUMS'
        Invoke-WebRequest "$base/$asset" -OutFile $zip -UseBasicParsing
        Invoke-WebRequest "$base/SHA256SUMS" -OutFile $sums -UseBasicParsing

        $hash = (Get-FileHash $zip -Algorithm SHA256).Hash
        if (-not (Select-String -Path $sums -SimpleMatch "$hash  $asset" -Quiet)) { throw "Checksum mismatch for $asset." }

        Expand-Archive $zip -DestinationPath $temp
        New-Item -ItemType Directory -Path $installDir -Force | Out-Null
        Copy-Item (Join-Path $temp 'hosta.exe') $installDir -Force
    } finally {
        Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
    }

    # Edit the raw registry value: [Environment]::GetEnvironmentVariable would expand
    # and permanently flatten entries such as %USERPROFILE%\bin.
    $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
    try {
        $path = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
        $entries = $path -split ';' | ForEach-Object { [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\') }
        if ($entries -notcontains $installDir) {
            $newPath = (@($path.TrimEnd(';'), $installDir) | Where-Object { $_ }) -join ';'
            $key.SetValue('Path', $newPath, 'ExpandString')
            # Clearing an unused variable broadcasts the change to running programs.
            [Environment]::SetEnvironmentVariable('HOSTA_INSTALL', $null, 'User')
        }
    } finally {
        $key.Close()
    }
    if (($env:Path -split ';') -notcontains $installDir) { $env:Path = "$env:Path;$installDir" }

    Write-Host "Installed Hosta $tag to $installDir. Run 'hosta' to start."
}
