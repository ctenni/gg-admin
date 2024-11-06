chcp 65001
@echo off
set PROTO_DIR=.\
set PB_DIR=..\pb
set OUT_DIR=..\
set PROTO_FILE=.\superAdmin.proto

for %%f in (%PROTO_DIR%\*.proto) do (
    echo 开始处理 %%f...
    goctl rpc protoc %PROTO_FILE% --go_out=%PB_DIR% --go-grpc_out=%PB_DIR% --zrpc_out=%OUT_DIR% -m -style goZero

    if %errorlevel% neq 0 (
        echo Error processing %%f
        exit /b 1
    )
)

echo %PROTO_FILE%  successfully!
pause
