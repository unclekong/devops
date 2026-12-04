$log = 'D:\WorkSpaces\cloudflare-tools\deploy\service-deps.log'
"START $(Get-Date)" | Out-File $log -Encoding utf8
sc.exe config DevOpsBackend depend= DevOpsMySQL | Out-File $log -Append -Encoding utf8
sc.exe config DevOpsNginx depend= DevOpsBackend | Out-File $log -Append -Encoding utf8
"END $(Get-Date)" | Out-File $log -Append -Encoding utf8
