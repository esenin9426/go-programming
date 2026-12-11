// Package atomicwrite — запись файла «всё или ничего».
//
// os.WriteFile(path, data) сначала обрезает файл, потом пишет. Если программа
// упадёт или кончится место на диске посередине, на месте конфига останется
// половина файла. Надёжная схема, которой пользуются базы данных и редакторы:
//
//  1. записать данные во временный файл в том же каталоге;
//  2. fsync — дождаться, что данные физически на диске;
//  3. rename поверх старого файла — на одной файловой системе это атомарно:
//     читатель увидит либо старую версию, либо новую, но не смесь;
//  4. fsync каталога — чтобы на диске сохранилась и сама замена.
package atomicwrite

import (
	"os"
	"path/filepath"
)

func WriteFile(path string, data []byte, perm os.FileMode) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*") // тот же каталог → та же ФС
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name()) // при ошибке не оставляем мусор
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(perm); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	// fsync каталога не поддерживается на некоторых ОС (Windows) — это не ошибка записи.
	if d, derr := os.Open(dir); derr == nil {
		d.Sync()
		d.Close()
	}
	return nil
}
