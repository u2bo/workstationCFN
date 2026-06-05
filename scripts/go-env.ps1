$env:GOROOT = "D:\AppGallery\Software\go"
$env:Path = "D:\AppGallery\Software\go\bin;$env:Path"
$env:GOCACHE = Join-Path (Resolve-Path ".") ".cache\go-build"
$env:GOMODCACHE = Join-Path (Resolve-Path ".") ".cache\go-mod"
New-Item -ItemType Directory -Force $env:GOCACHE | Out-Null
New-Item -ItemType Directory -Force $env:GOMODCACHE | Out-Null
& "D:\AppGallery\Software\go\bin\go.exe" @args
