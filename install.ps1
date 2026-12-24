# Install Nibble for the current user on Windows. No administrator rights needed.
#   irm https://raw.githubusercontent.com/rex9840/nibble/main/install.ps1 | iex
# Before that line, set $env:NIBBLE_AUTOSTART=1 to also start it at login,
# or $env:NIBBLE_UNINSTALL=1 to remove it (your pet's save is kept).
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    $dir = Join-Path $env:LOCALAPPDATA 'Programs\Nibble'
    $menu = Join-Path ([Environment]::GetFolderPath('Programs')) 'Nibble.lnk'
    $login = Join-Path ([Environment]::GetFolderPath('Startup')) 'Nibble.lnk'

    if (Get-Process nibble -ErrorAction SilentlyContinue) {
        throw 'Nibble is running. Right-click it, choose quit, and run this again.'
    }
    if ($env:NIBBLE_UNINSTALL) {
        Remove-Item $menu, $login, $dir -Recurse -Force -ErrorAction SilentlyContinue
        Write-Host "Removed Nibble. Your pet is still saved in $env:APPDATA\nibble"
        return
    }

    $base = 'https://github.com/rex9840/nibble/releases/latest/download'
    if ($env:NIBBLE_BASE) { $base = $env:NIBBLE_BASE }
    $tmp = Join-Path $env:TEMP ([Guid]::NewGuid())
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        foreach ($f in 'nibble-windows-amd64.exe', 'nibble.ico', 'SHA256SUMS') {
            Invoke-WebRequest "$base/$f" -OutFile (Join-Path $tmp $f) -UseBasicParsing
        }
        $sums = Get-Content (Join-Path $tmp 'SHA256SUMS')
        foreach ($f in 'nibble-windows-amd64.exe', 'nibble.ico') {
            $hash = (Get-FileHash (Join-Path $tmp $f) -Algorithm SHA256).Hash.ToLower()
            if ($sums -notcontains "$hash  $f") { throw "Checksum mismatch for $f. Nothing was installed." }
        }
        New-Item -ItemType Directory $dir -Force | Out-Null
        Copy-Item (Join-Path $tmp 'nibble-windows-amd64.exe') (Join-Path $dir 'nibble.exe') -Force
        Copy-Item (Join-Path $tmp 'nibble.ico') $dir -Force
    } finally {
        Remove-Item $tmp -Recurse -Force
    }

    $links = @($menu)
    if ($env:NIBBLE_AUTOSTART) { $links += $login }
    $shell = New-Object -ComObject WScript.Shell
    foreach ($path in $links) {
        $link = $shell.CreateShortcut($path)
        $link.TargetPath = Join-Path $dir 'nibble.exe'
        $link.IconLocation = Join-Path $dir 'nibble.ico'
        $link.Save()
    }
    Write-Host "Installed Nibble. Start it from the Start menu."
}
