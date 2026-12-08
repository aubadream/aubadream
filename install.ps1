# Installs Aubadream on Windows (Windows PowerShell 5.1 or PowerShell 7):
#
#   irm https://raw.githubusercontent.com/Aubadream/Aubadream/main/install.ps1 | iex
#
# It downloads the aubadream command of the latest release, checks its
# SHA-256, and lets it install the rest (aubadream update): the voice, the
# render worker and the agent skills. The Python package comes from PyPI:
# pip install aubadream. No account is needed.
#
#   $env:AUBADREAM_VERSION = '0.1.0'   a given release instead of the latest
#   $env:AUBADREAM_BIN_DIR             where the programs go (default ~\.local\bin)
#   $env:AUBADREAM_HOME                the install record (default ~\.aubadream)
#   $env:AUBADREAM_SKILLS_DIR          the skills (default ~\.claude\skills)
#   $env:AUBADREAM_RELEASES            another server than https://api.aubadream.com
#   $env:AUBADREAM_NO_PATH = '1'       leave the user's PATH alone

function Add-AubadreamPath([string]$Directory) {
    # Through the registry: the .NET call would expand every %VARIABLE% of
    # the PATH and write it back as fixed text.
    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    try {
        $current = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
        $known = $current.Split(';') | ForEach-Object { [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\') }
        if ($known -notcontains $Directory.TrimEnd('\')) {
            $new = if ($current) { $current.TrimEnd(';') + ';' + $Directory } else { $Directory }
            $key.SetValue('Path', $new, [Microsoft.Win32.RegistryValueKind]::ExpandString)
            # Tells running programs the environment changed.
            [Environment]::SetEnvironmentVariable('AUBADREAM_PATH_CHANGED', $null, 'User')
            Write-Host "added $Directory to your PATH (new terminals see it)"
        }
    }
    finally {
        $key.Close()
    }
    if ($env:Path.Split(';') -notcontains $Directory) {
        $env:Path = "$env:Path;$Directory"
    }
}

function Install-Aubadream {
    $ErrorActionPreference = 'Stop'
    # Windows PowerShell 5.1: its progress bar slows downloads many times,
    # and it may not offer TLS 1.2 by itself.
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    if (-not [Environment]::Is64BitOperatingSystem) { throw 'aubadream install: 64-bit Windows is needed' }
    $server = if ($env:AUBADREAM_RELEASES) { $env:AUBADREAM_RELEASES.TrimEnd('/') } else { 'https://api.aubadream.com' }
    $bin = if ($env:AUBADREAM_BIN_DIR) { $env:AUBADREAM_BIN_DIR } else { Join-Path $HOME '.local\bin' }
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ('aubadream-' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        $version = $env:AUBADREAM_VERSION
        if (-not $version) {
            Invoke-WebRequest -UseBasicParsing -Uri "$server/releases/latest/VERSION" -OutFile "$tmp\VERSION"
            $version = (Get-Content -Raw "$tmp\VERSION").Trim()
        }
        $file = 'aubadream-windows-amd64.exe'
        Write-Host "installing Aubadream $version (windows/amd64)"
        Invoke-WebRequest -UseBasicParsing -Uri "$server/releases/$version/SHA256SUMS" -OutFile "$tmp\SHA256SUMS"
        Invoke-WebRequest -UseBasicParsing -Uri "$server/releases/$version/$file" -OutFile "$tmp\$file"
        $want = Get-Content "$tmp\SHA256SUMS" | ForEach-Object {
            $parts = $_.Split([char[]]' ', [StringSplitOptions]::RemoveEmptyEntries)
            if ($parts.Count -eq 2 -and $parts[1] -eq $file) { $parts[0] }
        }
        if (-not $want) { throw "aubadream install: release $version has no $file" }
        if ((Get-FileHash -Algorithm SHA256 "$tmp\$file").Hash -ne $want) {
            throw "aubadream install: $file does not match its SHA-256: nothing installed"
        }

        New-Item -ItemType Directory -Force -Path $bin | Out-Null
        $target = Join-Path $bin 'aubadream.exe'
        # A running program cannot be overwritten, but it can be renamed;
        # aubadream update removes what is set aside.
        if (Test-Path $target) { Move-Item -Force $target "$target.$([DateTime]::Now.Ticks).old" }
        Move-Item -Force "$tmp\$file" $target
        if ($env:AUBADREAM_NO_PATH -ne '1') { Add-AubadreamPath $bin }

        & $target update --version $version @args
        if ($LASTEXITCODE -ne 0) { throw "aubadream install: aubadream update failed ($LASTEXITCODE)" }
    }
    finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }
}

Install-Aubadream @args
