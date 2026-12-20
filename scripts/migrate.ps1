Get-Content .env | ForEach-Object {
    if ($_ -match '^([^#][^=]+)=(.+)$') {
        Set-Item -Path "env:$($matches[1])" -Value $matches[2]
    }
}

$command = $args[0]
$name = $args[1]

switch ($command) {
    "up" { migrate -path migrations -database $env:DATABASE_URL up }
    "down" {migrate -path migrations -database $env:DATABASE_URL down}
    "create" { migrate create -ext sql -dir migrations -seq $name }
    "force" { migrate -path migrations -database $env:DATABASE_URL force $name }
}