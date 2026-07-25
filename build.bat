@echo off
g use 1.11.13-386
set PATH=D:\5CPP\RedPanda-CPP\mingw32\bin;%PATH%;
go get github.com/Mr-ShiHuaYu/gf/contrib/drivers/sqlitecgo/v2@main
go mod tidy
gf build
cp gf-demo1.db bin\windows_386
pause