# Дополнительная проверка файловой границы M6

Проверены изменения после исходного M6-комплекта. build_id 339dd84854a8dcdd, SHA-256 339dd84854a8dcdd0ac90f6ba0ae4357a5823ba1a4cad4f155bcdb7f81ef891c. Debug/Release, gofmt, go vet, go test: exit 0. Полный журнал — evidence/tests.jsonl.

- TestJunctionBoundary создаёт настоящий NTFS junction исключительно между собственными временными папками через FSCTL_SET_REPARSE_POINT, без командной оболочки, GUI, повышения прав и изменения политик. Чтение, запись, удаление, переименование, list/tree через junction отвергнуты; внешний контрольный файл сохранился, в том числе после Box.Close.
- TestWriteFailuresCleanup инъекцией ошибок проверяет disk-full (112), access-denied, короткую запись и ошибку закрытия. Дескриптор закрыт, частичный собственный файл удалён, другие файлы неизменны, следующая разрешённая загрузка работает. Физический диск не заполнялся. Это устранило оставление частичного учебного файла при ошибке записи.
- TestSymlinkBoundary по-прежнему skipped из-за права создания symlink; это отдельный тип проверки, не приписан к passed junction.
- Совместимый компилятор для race не обнаружен в PATH и обычных каталогах. Попытка получить переносной компилятор из официального GitHub API упёрлась в HTTPS Authentication failed; evidence/compiler_probe.txt. Защита и проверка TLS не отключались.

Чистый checkout 017aa1ea65bd52624aa877ff584ffb84dc66d2d8 прошёл Debug/Release, gofmt/vet/test, включая обе дополнительные проверки. Его source_dirty=false; evidence/clean_checkout.json.
