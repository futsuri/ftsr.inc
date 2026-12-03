# Проверка M1

Go 1.25.6 windows/amd64, CGO=0. scripts/build.ps1 Debug/Release: exit 0. scripts/test.ps1: gofmt, vet, test exit 0. Созданы Client.exe/Server.exe и Common Controls manifest. UI: только сборка, без визуального запуска. Зависимость x/sys закреплена v0.30.0 для совместимости с Go 1.25.6, автоматическая загрузка нового toolchain запрещена GOTOOLCHAIN=local.
