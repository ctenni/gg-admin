chcp 65001
@echo off
set PROTO_DIR=./
set OUT_DIR=../

for %%f in (%PROTO_DIR%\*.api) do (
    echo 开始处理 %%f...
    goctl api go -api %%f -dir %OUT_DIR% -style goZero

    if %errorlevel% neq 0 (
        echo Error processing %%f
        exit /b 1
    )
)

echo 所有api代码生成成功!
pause
