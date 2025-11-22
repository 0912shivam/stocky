# Stocky - PowerShell Build Script
# Usage: .\make.ps1 <command>

param(
    [Parameter(Position=0)]
    [string]$Command = "help"
)

function Show-Help {
    Write-Host "================================================================" -ForegroundColor Cyan
    Write-Host "                  Stocky - Build Commands                      " -ForegroundColor Cyan
    Write-Host "================================================================" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Available commands:" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "  .\make.ps1 run          " -NoNewline -ForegroundColor Green
    Write-Host "- Run the application (auto-creates DB)"
    Write-Host "  .\make.ps1 build        " -NoNewline -ForegroundColor Green
    Write-Host "- Build the application binary"
    Write-Host "  .\make.ps1 test         " -NoNewline -ForegroundColor Green
    Write-Host "- Run all tests"
    Write-Host "  .\make.ps1 migrate      " -NoNewline -ForegroundColor Green
    Write-Host "- Run database migrations only"
    Write-Host "  .\make.ps1 createdb     " -NoNewline -ForegroundColor Green
    Write-Host "- Create the database manually"
    Write-Host "  .\make.ps1 dropdb       " -NoNewline -ForegroundColor Green
    Write-Host "- Drop the database (WARNING: deletes data)"
    Write-Host "  .\make.ps1 clean        " -NoNewline -ForegroundColor Green
    Write-Host "- Remove build artifacts"
    Write-Host "  .\make.ps1 install      " -NoNewline -ForegroundColor Green
    Write-Host "- Install Go dependencies"
    Write-Host "  .\make.ps1 start-pg     " -NoNewline -ForegroundColor Green
    Write-Host "- Start PostgreSQL service"
    Write-Host ""
    Write-Host "Quick Start:" -ForegroundColor Yellow
    Write-Host "  1. Ensure PostgreSQL is running: .\make.ps1 start-pg"
    Write-Host "  2. Run application: .\make.ps1 run"
    Write-Host "  3. Visit: http://localhost:8080/health" -ForegroundColor Cyan
    Write-Host ""
}

function Invoke-Run {
    Write-Host "================================================================" -ForegroundColor Cyan
    Write-Host "Starting Stocky Application..." -ForegroundColor Cyan
    Write-Host "================================================================" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Pre-flight Checks:" -ForegroundColor Yellow
    Write-Host "   - Loading environment variables from .env" -ForegroundColor Green
    Write-Host "   - Checking PostgreSQL connection" -ForegroundColor Green
    Write-Host "   - Auto-creating database if needed" -ForegroundColor Green
    Write-Host "   - Running migrations" -ForegroundColor Green
    Write-Host ""
    & "C:\Program Files\Go\bin\go.exe" run cmd/server/main.go
}

function Invoke-Build {
    Write-Host "Building Stocky application..." -ForegroundColor Yellow
    & "C:\Program Files\Go\bin\go.exe" build -o bin/stocky.exe cmd/server/main.go
    if ($LASTEXITCODE -eq 0) {
        Write-Host "[OK] Build complete: bin/stocky.exe" -ForegroundColor Green
    } else {
        Write-Host "[ERROR] Build failed" -ForegroundColor Red
    }
}

function Invoke-Test {
    Write-Host "Running tests..." -ForegroundColor Yellow
    & "C:\Program Files\Go\bin\go.exe" test -v ./...
    if ($LASTEXITCODE -eq 0) {
        Write-Host "[OK] All tests passed" -ForegroundColor Green
    } else {
        Write-Host "[ERROR] Some tests failed" -ForegroundColor Red
    }
}

function Invoke-Migrate {
    Write-Host "Running database migrations..." -ForegroundColor Yellow
    Write-Host "Note: Database must exist. Use 'createdb' if needed." -ForegroundColor Gray
    & "C:\Program Files\Go\bin\go.exe" run cmd/server/main.go
}

function Invoke-CreateDB {
    Write-Host "Creating database 'assignment'..." -ForegroundColor Yellow
    $env:PGPASSWORD = "postgres"
    & "C:\Program Files\PostgreSQL\16\bin\psql.exe" -U postgres -c "CREATE DATABASE assignment;"
    if ($LASTEXITCODE -eq 0) {
        Write-Host "[OK] Database created successfully" -ForegroundColor Green
    } else {
        Write-Host "[WARN] Database may already exist or check PostgreSQL credentials" -ForegroundColor Yellow
    }
}

function Invoke-DropDB {
    Write-Host "[WARNING] This will delete all data!" -ForegroundColor Red
    $confirm = Read-Host "Are you sure you want to drop the database? (yes/no)"
    if ($confirm -eq "yes") {
        Write-Host "Dropping database..." -ForegroundColor Yellow
        $env:PGPASSWORD = "postgres"
        & "C:\Program Files\PostgreSQL\16\bin\psql.exe" -U postgres -c "DROP DATABASE IF EXISTS assignment;"
        if ($LASTEXITCODE -eq 0) {
            Write-Host "[OK] Database dropped" -ForegroundColor Green
        } else {
            Write-Host "[ERROR] Failed to drop database" -ForegroundColor Red
        }
    } else {
        Write-Host "[CANCEL] Operation cancelled" -ForegroundColor Yellow
    }
}

function Invoke-Clean {
    Write-Host "Cleaning build artifacts..." -ForegroundColor Yellow
    if (Test-Path "bin/stocky.exe") {
        Remove-Item "bin/stocky.exe" -Force
        Write-Host "[OK] Removed bin/stocky.exe" -ForegroundColor Green
    }
    Write-Host "[OK] Clean complete" -ForegroundColor Green
}

function Invoke-Install {
    Write-Host "Installing Go dependencies..." -ForegroundColor Yellow
    & "C:\Program Files\Go\bin\go.exe" mod download
    & "C:\Program Files\Go\bin\go.exe" mod tidy
    if ($LASTEXITCODE -eq 0) {
        Write-Host "[OK] Dependencies installed" -ForegroundColor Green
    } else {
        Write-Host "[ERROR] Failed to install dependencies" -ForegroundColor Red
    }
}

function Invoke-StartPostgres {
    Write-Host "Starting PostgreSQL service..." -ForegroundColor Yellow
    try {
        Start-Service -Name "postgresql-x64-16" -ErrorAction Stop
        Write-Host "[OK] PostgreSQL service started" -ForegroundColor Green
    } catch {
        $service = Get-Service -Name "postgresql-x64-16" -ErrorAction SilentlyContinue
        if ($service.Status -eq "Running") {
            Write-Host "[OK] PostgreSQL is already running" -ForegroundColor Green
        } else {
            Write-Host "[ERROR] Failed to start PostgreSQL. Run PowerShell as Administrator." -ForegroundColor Red
        }
    }
}

# Command routing
switch ($Command.ToLower()) {
    "help" { Show-Help }
    "run" { Invoke-Run }
    "build" { Invoke-Build }
    "test" { Invoke-Test }
    "migrate" { Invoke-Migrate }
    "createdb" { Invoke-CreateDB }
    "dropdb" { Invoke-DropDB }
    "clean" { Invoke-Clean }
    "install" { Invoke-Install }
    "start-pg" { Invoke-StartPostgres }
    default {
        Write-Host "[ERROR] Unknown command: $Command" -ForegroundColor Red
        Write-Host ""
        Show-Help
    }
}
