<#
.SYNOPSIS
Installs, checks or removes the scheduled native session on a Windows host.

.DESCRIPTION
The session itself is native-tick.sh, run under Git Bash (which Claude Code on
Windows already needs). This script checks the host and registers a Task
Scheduler task that runs it. Run it from the dedicated checkout of the loop's
repository the session will use, never from a working copy you edit: every run
resets that checkout to origin/main.

  .\native\install-windows.ps1 check
  .\native\install-windows.ps1 install [-Machine windows-desktop] [-At 04:10] [-EveryHours 6]
  .\native\install-windows.ps1 uninstall

check reports only: it builds dist/wf and changes nothing else. What a host
needs beyond the tools below (Hyper-V, a container runtime, cached images) is
each product repository's to say, as toolchain_check and native.check in its
profile; wf native -check runs them.

The task runs as you, only while you are logged on (no stored password), and
does not run elevated: Hyper-V work needs your account in the local
"Hyper-V Administrators" group instead of admin rights.
#>
param(
    [Parameter(Position = 0)][ValidateSet('check', 'install', 'uninstall')][string]$Command = 'check',
    [string]$Machine = 'windows-desktop',
    [string]$At = '04:10',
    [int]$EveryHours = 6
)
$ErrorActionPreference = 'Stop'
$TaskName = 'BuildWarden native tick'
$Repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$script:Problems = 0
function Ok($m) { Write-Host "  ok    $m" }
function Bad($m) { Write-Host "  FAIL  $m"; $script:Problems++ }
function Warn($m) { Write-Host "  warn  $m" }

function Find-Bash {
    foreach ($p in @("$env:ProgramFiles\Git\bin\bash.exe", "${env:ProgramFiles(x86)}\Git\bin\bash.exe",
            "$env:LOCALAPPDATA\Programs\Git\bin\bash.exe")) {
        if ($p -and (Test-Path $p)) { return $p }
    }
    return $null
}

# Runs a command in Git Bash with the PATH native-tick.sh uses; returns its output, $null on failure.
function In-Bash($bash, $cmd) {
    $out = & $bash -lc "export PATH=`"`$HOME/.local/bin:`$PATH`"; $cmd" 2>$null
    if ($LASTEXITCODE -ne 0) { return $null }
    return ($out -join "`n")
}

# Check-Machine builds wf from this checkout and runs wf native -check on the
# queue branch as origin has it: config.yaml lists the machine, each clone it
# lists is at .dev/checkouts/<owner>/<name>, names that repository and is
# clean, and each profile's toolchain_check and the native.check of each host
# the machine serves pass. A missing clone is reported with the command for
# the owner; nothing is cloned.
function Check-Machine($bash) {
    $r = $script:UnixRepo
    # No double quotes inside: Windows PowerShell passes them to bash.exe
    # unreliably, and mktemp's path has no spaces.
    $cmd = "t=`$(mktemp -d) && (cd '$r' && make build >/dev/null) && " +
        "git -C '$r' archive origin/queue | tar -x -C `$t && " +
        "'$r/dist/wf' -state `$t -checkouts '$r/.dev/checkouts' native -machine '$Machine' -check; " +
        "rc=`$?; rm -rf `$t; exit `$rc"
    $out = & $bash -lc "export PATH=`"`$HOME/.local/bin:`$PATH`"; $cmd" 2>&1
    $ok = $LASTEXITCODE -eq 0
    if ($out) { Write-Host ($out -join "`n") }
    if ($ok) { Ok 'machine, clones and profiles (wf native -check)' } else { Bad 'make build or wf native -check: see above' }
}

function Check {
    Write-Host "Checking $Repo for machine $Machine"
    # Check with the PATH a scheduled task gets (the registry's), not this
    # shell's, which misses anything installed since it started.
    $env:Path = [Environment]::GetEnvironmentVariable('Path', 'Machine') + ';' + [Environment]::GetEnvironmentVariable('Path', 'User')
    $bash = Find-Bash
    if (-not $bash) { Bad 'Git Bash not found (install Git for Windows; Claude Code needs it too)'; return }
    Ok "Git Bash: $bash"
    $script:Bash = $bash
    $script:UnixRepo = In-Bash $bash "cygpath -u '$Repo'"
    $r = $script:UnixRepo
    # jq: the wrapper's check that sessions are recorded privately (FLOW-18).
    foreach ($t in 'git', 'go', 'make', 'jq', 'claude') {
        $p = In-Bash $bash "command -v $t"
        if ($p) { Ok "${t}: $p" } else { Bad "$t not on PATH in Git Bash" }
    }
    $auth = In-Bash $bash 'claude auth status'
    if ($auth -match '"loggedIn":\s*true') { Ok 'claude is logged in' }
    elseif ($auth) { Bad "claude is not logged in: run 'claude' once and sign in" }
    else { Warn "could not read 'claude auth status': make sure claude is logged in" }
    if (In-Bash $bash 'command -v entire') { Ok 'entire: sessions will be recorded (FLOW-18)' }
    else { Warn 'entire not installed: sessions will not be recorded (FLOW-18)' }

    $url = In-Bash $bash "git -C '$r' remote get-url origin"
    if ($url -match 'buildwarden/buildwarden-ai-workflow(\.git)?$') { Ok "origin is $url" }
    else { Bad "origin is '$url', want buildwarden/buildwarden-ai-workflow" }
    if ((In-Bash $bash "git -C '$r' status --porcelain --untracked-files=no") -eq '') { Ok 'checkout is clean' }
    else { Bad 'checkout has local changes; use a dedicated clone' }
    # The routes by which a session runs a branch's script and pushes a branch.
    foreach ($s in 'native-run.sh', 'native-push.sh') {
        if (In-Bash $bash "test -x '$r/native/$s' && echo yes") { Ok "$s is executable" }
        else { Bad "native/$s is missing or not executable" }
    }
    if ($null -ne (In-Bash $bash "git -C '$r' fetch -q origin queue")) { Ok 'can fetch origin' }
    else { Bad "cannot fetch origin's queue branch" }
    if ($null -ne (In-Bash $bash "git -C '$r' push --dry-run -q origin refs/remotes/origin/queue:refs/heads/queue")) {
        Ok 'can push the queue branch'
    } else { Bad 'cannot push the queue branch (credentials?)' }

    Check-Machine $bash

    $drive = (Get-Item $Repo).PSDrive
    $freeGb = [int]($drive.Free / 1GB)
    if ($freeGb -ge 40) { Ok "${freeGb}G free on $($drive.Name):" } else { Warn "${freeGb}G free; runs skip below 40G (BW_MIN_FREE_GB)" }
    if (Get-ScheduledTask -TaskName $TaskName -ErrorAction SilentlyContinue) { Ok "installed: task '$TaskName'" } else { Warn 'not installed yet' }
    if ($script:Problems -eq 0) { Write-Host 'Ready.' } else { Write-Host "$($script:Problems) problem(s)." }
}

switch ($Command) {
    'check' { Check; if ($script:Problems) { exit 1 } }
    'install' {
        Check
        if ($script:Problems) { Write-Host 'Fix the problems above first.'; exit 1 }
        $arg = "-lc `"'$($script:UnixRepo)/native/native-tick.sh' $Machine`""
        $action = New-ScheduledTaskAction -Execute $script:Bash -Argument $arg -WorkingDirectory $Repo
        $trigger = New-ScheduledTaskTrigger -Daily -At $At
        $rep = New-ScheduledTaskTrigger -Once -At $At -RepetitionInterval (New-TimeSpan -Hours $EveryHours) -RepetitionDuration (New-TimeSpan -Days 1)
        $trigger.Repetition = $rep.Repetition
        $settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
            -ExecutionTimeLimit (New-TimeSpan -Hours 6) -MultipleInstances IgnoreNew
        $principal = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Limited
        Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger -Settings $settings `
            -Principal $principal -Description 'BuildWarden scheduled native session (native/native-tick.sh)' -Force | Out-Null
        Write-Host "Installed '$TaskName': from $At every $EveryHours h for machine $Machine. Idle runs start no agent."
        Write-Host 'Logs: ~/.local/state/buildwarden-native/logs/ (in Git Bash)'
        Write-Host "Try one run now: Start-ScheduledTask -TaskName '$TaskName'"
    }
    'uninstall' {
        Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false -ErrorAction SilentlyContinue
        Write-Host "Removed '$TaskName'. Logs and saved leftovers stay in ~/.local/state/buildwarden-native."
    }
}
