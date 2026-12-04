$log = 'D:\WorkSpaces\cloudflare-tools\deploy\rebuild-backend.log'
"START $(Get-Date)" | Out-File $log -Encoding utf8
$serverDir = 'D:\WorkSpaces\cloudflare-tools\server'
$go = 'D:\WorkSpaces\cloudflare-tools\.tools\go\go\bin\go.exe'

try {
    Stop-Service DevOpsNginx -Force -ErrorAction SilentlyContinue
    Stop-Service DevOpsBackend -Force -ErrorAction Stop
    'BACKEND_STOPPED' | Out-File $log -Append -Encoding utf8

    Set-Location $serverDir
    $env:GOPROXY = 'https://goproxy.cn,direct'
    & $go build -o devops-server.exe . *>> $log
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }
    'BUILD_OK' | Out-File $log -Append -Encoding utf8

    Start-Service DevOpsBackend -ErrorAction Stop
    Start-Sleep -Seconds 5
    'BACKEND_STARTED' | Out-File $log -Append -Encoding utf8

    Start-Service DevOpsNginx -ErrorAction Stop
    Start-Sleep -Seconds 3
    'NGINX_STARTED' | Out-File $log -Append -Encoding utf8
} catch {
    "ERROR: $($_.Exception.Message)" | Out-File $log -Append -Encoding utf8
    Start-Service DevOpsBackend -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 3
    Start-Service DevOpsNginx -ErrorAction SilentlyContinue
} finally {
    sc.exe query DevOpsBackend | Out-File $log -Append -Encoding utf8
    sc.exe query DevOpsNginx | Out-File $log -Append -Encoding utf8
    "END $(Get-Date)" | Out-File $log -Append -Encoding utf8
}
