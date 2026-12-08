@echo off
chcp 65001 >nul
cd /d "%~dp0"

if not exist "bin\saserver.exe" (
    echo 找不到 bin\saserver.exe，请先在 server 目录编译服务端。
    pause
    exit /b 1
)

netstat -ano | findstr /C:"127.0.0.1:8800" | findstr "LISTENING" >nul
if not errorlevel 1 (
    echo 服务端已经在运行： http://127.0.0.1:8800/
    pause
    exit /b 0
)

echo 正在启动石器时代服务端...
echo 浏览器打开 http://127.0.0.1:8800/
echo 关闭本窗口即可停止服务。
echo.

bin\saserver.exe
echo.
echo 服务端已退出。
pause
