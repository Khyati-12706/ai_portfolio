@echo off
echo ========================================
echo    🤖 AI Portfolio Generator
echo ========================================
echo.

REM Check if .env file exists
if not exist ".env" (
    echo ⚠️  WARNING: .env file not found!
    echo.
    echo Please create a .env file with your Gemini API key:
    echo.
    echo 1. Copy env.example to .env
    echo 2. Edit .env and add your GEMINI_API_KEY
    echo.
    echo Get your API key from: https://makersuite.google.com/app/apikey
    echo.
    pause
    exit /b 1
)

echo ✅ Starting AI Portfolio Generator...
echo 📍 Server will be available at: http://localhost:8080
echo.
echo Press Ctrl+C to stop the server
echo.

REM Set environment variable from .env file
for /f "tokens=1,2 delims==" %%a in (.env) do set %%a=%%b

go run main.go

pause
