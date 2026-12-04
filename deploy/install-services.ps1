$ErrorActionPreference = 'Stop'
Start-Transcript -Path 'D:\WorkSpaces\cloudflare-tools\deploy\install-services.log' -Force

$mysql = 'D:\WorkSpaces\cloudflare-tools\.tools\mysql-8.4.10-winx64'
$nssm = 'D:\WorkSpaces\cloudflare-tools\.tools\nssm-2.24\win64\nssm.exe'
$serverDir = 'D:\WorkSpaces\cloudflare-tools\server'
$nginx = 'D:\WorkSpaces\cloudflare-tools\.tools\nginx-1.28.0'

Write-Host '=== 清理同名旧服务 ==='
foreach ($svc in 'DevOpsBackend', 'DevOpsNginx', 'DevOpsMySQL') {
    sc.exe query $svc *> $null
    if ($LASTEXITCODE -eq 0) {
        sc.exe stop $svc *> $null
        Start-Sleep -Seconds 2
        sc.exe delete $svc *> $null
        Start-Sleep -Seconds 2
    }
}

Write-Host '=== 注册 MySQL 服务 ==='
& "$mysql\bin\mysqld.exe" --install DevOpsMySQL --defaults-file="$mysql\my.ini"
if ($LASTEXITCODE -ne 0) { throw 'MySQL 服务安装失败' }
sc.exe config DevOpsMySQL start= auto | Out-Null
Start-Service DevOpsMySQL
Start-Sleep -Seconds 6

Write-Host '=== 注册后端服务 ==='
& $nssm install DevOpsBackend "$serverDir\devops-server.exe" '-c' "$serverDir\config.prod.yaml"
& $nssm set DevOpsBackend AppDirectory $serverDir
& $nssm set DevOpsBackend AppEnvironmentExtra GIN_MODE=release
& $nssm set DevOpsBackend Start SERVICE_AUTO_START
& $nssm set DevOpsBackend AppStdout "$serverDir\logs\backend-service.out.log"
& $nssm set DevOpsBackend AppStderr "$serverDir\logs\backend-service.err.log"
& $nssm set DevOpsBackend AppRotateFiles 1
Start-Service DevOpsBackend
Start-Sleep -Seconds 4

Write-Host '=== 注册 Nginx 服务 ==='
$nginxPrefix = $nginx.Replace('\', '/') + '/'
& $nssm install DevOpsNginx "$nginx\nginx.exe" '-p' $nginxPrefix '-c' 'conf/devops.conf'
& $nssm set DevOpsNginx AppDirectory $nginx
& $nssm set DevOpsNginx Start SERVICE_AUTO_START
Start-Service DevOpsNginx
Start-Sleep -Seconds 4

Write-Host '=== 服务状态 ==='
Get-Service DevOpsMySQL, DevOpsBackend, DevOpsNginx | Select-Object Name, Status, StartType | Format-Table -AutoSize
Stop-Transcript
