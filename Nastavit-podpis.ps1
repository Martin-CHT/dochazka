# Windows PowerShell 5.1+ / JDK 17+ / GitHub CLI. Run under the repository owner's Windows account.
$ErrorActionPreference = 'Stop'
$repo = 'Martin-CHT/dochazka'
$dir = Join-Path $env:LOCALAPPDATA 'Dochazka\Podpis'
$file = Join-Path $dir 'dochazka.p12'
$vault = Join-Path $dir 'heslo.dpapi'
$aliasName = 'dochazka-release'
Get-Command gh -ErrorAction Stop | Out-Null
Get-Command keytool -ErrorAction Stop | Out-Null
$who = gh api user --jq '.login'
if ($LASTEXITCODE -ne 0 -or $who -ne 'Martin-CHT') {throw 'Pouzij gh auth login pro Martin-CHT.'}
function Set-SigningSecret([string]$Name,[string]$Value) {
    $Value | gh secret set $Name --repo $repo
    if ($LASTEXITCODE -ne 0) {throw "Nelze ulozit $Name"}
}
$existing = gh secret list --repo $repo --json name --jq '.[].name'
if ($LASTEXITCODE -ne 0) {throw 'Nelze overit existujici klice.'}
if ($existing -contains 'ANDROID_KEYSTORE_BASE64') {throw 'Podpis uz existuje. Nebudu jej nahrazovat.'}
if ((Test-Path $file) -ne (Test-Path $vault)) {throw 'Neuplna mistni zaloha klice. Obnovte ji pred pokracovanim.'}
try {
    if (!(Test-Path $file)) {
        if ($existing -match '^ANDROID_(KEYSTORE_PASSWORD|KEY_ALIAS|KEY_PASSWORD)$') {throw 'Na GitHubu je neuplny podpis. Nejdrive zkontrolujte stavajici zalohu.'}
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        $bytes = New-Object byte[] 36
        $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
        $rng.GetBytes($bytes)
        $rng.Dispose()
        $env:DOCHAZKA_KEY_PASS = [Convert]::ToBase64String($bytes)
        ConvertTo-SecureString $env:DOCHAZKA_KEY_PASS -AsPlainText -Force | ConvertFrom-SecureString | Set-Content -Path $vault
        keytool -genkeypair -storetype PKCS12 -keystore $file -alias $aliasName -storepass:env DOCHAZKA_KEY_PASS -keyalg RSA -keysize 3072 -validity 12000 -dname 'CN=Dochazka, O=Martin-CHT, C=CZ'
        if ($LASTEXITCODE -ne 0) {throw 'Vytvoreni klice selhalo.'}
    } else {
        $secure = Get-Content -Path $vault | ConvertTo-SecureString
        $env:DOCHAZKA_KEY_PASS = [Net.NetworkCredential]::new('', $secure).Password
    }
    keytool -list -keystore $file -storepass:env DOCHAZKA_KEY_PASS -alias $aliasName
    if ($LASTEXITCODE -ne 0) {throw 'Chybny klic.'}
    Set-SigningSecret 'ANDROID_KEY_ALIAS' $aliasName
    Set-SigningSecret 'ANDROID_KEY_PASSWORD' $env:DOCHAZKA_KEY_PASS
    Set-SigningSecret 'ANDROID_KEYSTORE_PASSWORD' $env:DOCHAZKA_KEY_PASS
    Set-SigningSecret 'ANDROID_KEYSTORE_BASE64' ([Convert]::ToBase64String([IO.File]::ReadAllBytes($file)))
    Write-Host "Hotovo. Klic je v $file. Soubor DPAPI je vazan na tento profil Windows."
    if ((Read-Host 'Vytvorit prenosnou zalohu s vlastnim heslem? [A/N]') -eq 'A') {
        $copy = Join-Path $dir ('zaloha-' + (Get-Date -Format yyyyMMdd-HHmmss) + '.p12')
        keytool -importkeystore -srckeystore $file -srcstorepass:env DOCHAZKA_KEY_PASS -srcstoretype PKCS12 -destkeystore $copy -deststoretype PKCS12
        if ($LASTEXITCODE -ne 0) {throw 'Zaloha selhala. Puvodni klic je ulozen.'}
        Write-Host "Zalohu $copy ulozte mimo tento pocitac."
    }
    gh workflow run build.yml --ref main --repo $repo
    if ($LASTEXITCODE -ne 0) {throw 'Klic je ulozen. Sestaveni spustte z GitHub Actions.'}
} finally {
    Remove-Item Env:\DOCHAZKA_KEY_PASS -ErrorAction SilentlyContinue
}
