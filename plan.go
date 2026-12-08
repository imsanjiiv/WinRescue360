package main

type step struct {
	name, exe string
	args      []string
}

func ps(name, code string) step {
	return step{name, "WindowsPowerShell/v1.0/powershell.exe", []string{"-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; try { " + code + " } catch { Write-Output ('ERROR: '+$_.Exception.Message); exit 1 }"}}
}
func native(name, exe string, args ...string) step { return step{name, exe, args} }
func plan(id int) []step {
	health := []step{ps("Checking memory and processor", `Get-CimInstance Win32_OperatingSystem | Select Caption,@{n='Free RAM (MB)';e={[math]::Round($_.FreePhysicalMemory/1024)}},@{n='Total RAM (MB)';e={[math]::Round($_.TotalVisibleMemorySize/1024)}} | Format-List; Get-CimInstance Win32_Processor | Select Name,LoadPercentage | Format-Table; Get-Process | Sort WorkingSet64 -Descending | Select -First 8 Name,@{n='RAM MB';e={[math]::Round($_.WorkingSet64/1MB)}} | Format-Table`), ps("Checking disk space and startup apps", `Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | Select DeviceID,@{n='Free GB';e={[math]::Round($_.FreeSpace/1GB,1)}} | Format-Table; Get-CimInstance Win32_StartupCommand | Select Name,Location | Format-Table`)}
	net := []step{native("Checking network configuration", "ipconfig.exe", "/all"), ps("Checking internet access", `Resolve-DnsName www.microsoft.com | Format-Table; $r=Test-NetConnection www.microsoft.com -Port 443 -WarningAction SilentlyContinue; $r | Format-List ComputerName,TcpTestSucceeded; if(-not $r.TcpTestSucceeded){throw 'Internet HTTPS test failed'}`)}
	printer := ps("Checking printers and print service", `Get-Service Spooler | Format-List Name,Status,StartType; Get-CimInstance Win32_Printer | Select Name,PortName,WorkOffline,PrinterStatus | Format-Table; Get-CimInstance Win32_PrintJob | Select Name,JobStatus | Format-Table`)
	cast := native("Checking wireless display compatibility", "netsh.exe", "wlan", "show", "drivers")
	switch id {
	case 1:
		return append(health, ps("Removing old temporary files", `$p=Join-Path $env:LOCALAPPDATA 'Temp'; $r=Get-Item -LiteralPath $p; if($r.Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Unsafe temp path; skipped'}; $n=0;$b=0; Get-ChildItem -LiteralPath $p -File | Where-Object {$_.LastWriteTime -lt (Get-Date).AddDays(-7) -and -not ($_.Attributes -band [IO.FileAttributes]::ReparsePoint)} | ForEach-Object {try {$size=$_.Length; Remove-Item -LiteralPath $_.FullName -ErrorAction Stop; $n++;$b+=$size}catch{}}; "Removed $n old files; recovered $([math]::Round($b/1MB,1)) MB"`))
	case 2:
		return append([]step{native("Refreshing DNS cache", "ipconfig.exe", "/flushdns")}, net...)
	case 3:
		return []step{ps("Recovering print service (jobs retained)", `$s=Get-Service Spooler; if($s.StartType -eq 'Disabled'){throw 'Print service disabled by settings or policy'}; if($s.Status -eq 'Running'){Restart-Service Spooler}else{Start-Service Spooler}; Get-Service Spooler`), printer}
	case 4:
		return []step{cast, native("Checking Wi-Fi connection", "netsh.exe", "wlan", "show", "interfaces")}
	case 5:
		return []step{ps("Creating a restore point", restoreCode), native("Repairing Windows components", "dism.exe", "/Online", "/Cleanup-Image", "/RestoreHealth"), native("Repairing system files", "sfc.exe", "/scannow"), native("Checking system drive", "chkdsk.exe", "/scan")}
	case 6:
		return append(append(append(health, net...), printer, cast), ps("Checking recent crash events", `Get-WinEvent -FilterHashtable @{LogName='System';Level=1,2;StartTime=(Get-Date).AddDays(-7)} -MaxEvents 20 -ErrorAction SilentlyContinue | Select TimeCreated,Id,ProviderName,Message | Format-List`), ps("Checking physical disk health", `Get-PhysicalDisk | Select FriendlyName,HealthStatus,OperationalStatus | Format-Table`))
	case 7:
		return []step{ps("Restarting Wi-Fi service", `$s=Get-Service WlanSvc; if($s.StartType -eq 'Disabled'){throw 'Wi-Fi service disabled by settings or policy'}; if($s.Status -eq 'Running'){Restart-Service WlanSvc}else{Start-Service WlanSvc}; Get-Service WlanSvc`)}
	case 9:
		return []step{ps("Enabling protection and creating a restore point", enableRestoreCode+createPoint)}
	case 8:
		return []step{ps("Running Microsoft Defender quick scan", `Start-MpScan -ScanType QuickScan`)}
	}
	return nil
}
func needsAdmin(id int) bool { return id == 2 || id == 3 || id == 5 || id == 7 || id == 8 || id == 9 }

const restorePreflight = `$os=Get-CimInstance Win32_OperatingSystem; if($os.ProductType -ne 1){throw 'System Restore is available on Windows client PCs only'}; $policy=Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Policies\Microsoft\Windows NT\SystemRestore' -ErrorAction SilentlyContinue; if($policy.DisableSR -eq 1 -or $policy.DisableConfig -eq 1){throw 'System Protection is restricted by organization policy'}; foreach($name in @('VSS','swprv','Schedule','winmgmt','EventSystem','SENS','RpcSs')){$svc=Get-Service $name; Write-Output "$name : $($svc.Status) / $($svc.StartType)"; if($svc.StartType -eq 'Disabled'){throw "$name is disabled. Ask your PC administrator to check this service startup configuration. WinRescue will not override disabled services."}}; `
const createPoint = `$tag='WinRescue360 '+[guid]::NewGuid().ToString('N'); $creationError=$null; try {Checkpoint-Computer -Description $tag -RestorePointType MODIFY_SETTINGS -WarningAction Stop} catch {$creationError=$_.Exception.Message}; $points=@(); for($attempt=0;$attempt -lt 6;$attempt++){ $points=@(Get-ComputerRestorePoint -ErrorAction Stop); $point=$points | Where-Object {$_.Description -eq $tag} | Select-Object -First 1; if($point){Write-Output ('New restore point verified: '+$point.SequenceNumber); return}; if($attempt -lt 5){Start-Sleep -Seconds 2} }; if($creationError){Write-Output ('Creation message: '+$creationError)}; $recent=$points | Where-Object {try {if($_.CreationTime -is [datetime]){$d=$_.CreationTime}else{try{$d=[System.Management.ManagementDateTimeConverter]::ToDateTime([string]$_.CreationTime)}catch{$d=[datetime]::Parse([string]$_.CreationTime)}}; $d -ge (Get-Date).AddHours(-24) -and $d -le (Get-Date)}catch{$false}} | Sort-Object SequenceNumber -Descending | Select-Object -First 1; if($recent){Write-Output ('Existing restore point from the past 24 hours: '+$recent.SequenceNumber); if($allowRecent){Write-Output 'Using existing recent checkpoint with user consent; no new checkpoint created.'; return}; throw 'A recent restore point already exists. Windows may limit creation to one per day. Deep repair can use it with your consent.'}; throw 'No restore point could be verified. Click System Protection, select your Windows drive, click Configure, turn on protection and check available disk space. Then choose Create restore point.'`

// Deep repair may use an existing recent checkpoint only after explicit user consent.
const restoreCode = restorePreflight + protectionSetup + ` $allowRecent=$true; ` + createPoint
const enableRestoreCode = restorePreflight + protectionSetup + ` $allowRecent=$false; `

const protectionSetup = `Write-Output 'Checking Windows drive protection and recovery services'; $disk=Get-CimInstance Win32_LogicalDisk -Filter ("DeviceID='"+$env:SystemDrive+"'"); Write-Output ('Free space (GB): '+[math]::Round($disk.FreeSpace/1GB,2)); foreach($name in @('VSS','swprv')){try{Start-Service -Name $name -ErrorAction Stop; Write-Output "$name started"}catch{throw ("Cannot start $name : "+$_.Exception.Message)}}; try{Enable-ComputerRestore -Drive ($env:SystemDrive+'\'); Write-Output 'System Protection enable request completed.'}catch{throw ('Cannot enable System Protection: '+$_.Exception.Message)}; `
