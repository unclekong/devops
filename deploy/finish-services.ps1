$log = 'D:\WorkSpaces\cloudflare-tools\deploy\finish-services.log'
"START $(Get-Date)" | Out-File $log -Encoding utf8
$nssm = 'D:\WorkSpaces\cloudflare-tools\.tools\nssm-2.24\win64\nssm.exe'
$serverDir = 'D:\WorkSpaces\cloudflare-tools\server'
$nginx = 'D:\WorkSpaces\cloudflare-tools\.tools\nginx-1.28.0'

try {
    & $nssm set DevOpsBackend AppStderr "$serverDir\logs\backend-service.err.log" | Out-Null
    & $nssm set DevOpsBackend AppRotateFiles 1 | Out-Null
    Start-Service DevOpsBackend -ErrorAction Stop
    'BACKEND_STARTED' | Out-File $log -Append -Encoding utf8
} catch {
    "BACKEND_ERROR: $($_.Exception.Message)" | Out-File $log -Append -Encoding utf8
}
Start-Sleep -Seconds 4
sc.exe query DevOpsBackend | Out-File $log -Append -Encoding utf8

try {
    sc.exe query DevOpsNginx *> $null
    if ($LASTEXITCODE -eq 0) {
        sc.exe stop DevOpsNginx *> $null
        Start-Sleep -Seconds 2
        sc.exe delete DevOpsNginx *> $null
        Start-Sleep -Seconds 2
    }
    $prefix = $nginx.Replace('\', '/') + '/'
    & $nssm install DevOpsNginx "$nginx\nginx.exe" '-p' $prefix '-c' 'conf/devops.conf' | Out-Null
    & $nssm set DevOpsNginx AppDirectory $nginx | Out-Null
    & $nssm set DevOpsNginx Start SERVICE_AUTO_START | Out-Null
    Start-Service DevOpsNginx -ErrorAction Stop
    'NGINX_STARTED' | Out-File $log -Append -Encoding utf8
} catch {
    "NGINX_ERROR: $($_.Exception.Message)" | Out-File $log -Append -Encoding utf8
}
Start-Sleep -Seconds 4
Get-Service DevOpsMySQL, DevOpsBackend, DevOpsNginx -ErrorAction SilentlyContinue |
    Format-Table Name, Status, StartType -AutoSize | Out-String |
    Out-File $log -Append -Encoding utf8
"END $(Get-Date)" | Out-File $log -Append -Encoding utf8
