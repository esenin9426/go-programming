//go:build !solution

// Упражнение: конфигурация из переменных окружения.
//
// Load читает настройки сервиса через функцию getenv (в программе это
// os.Getenv, в тесте — map), как принято в 12-factor приложениях:
//
//	PORT          — число 1..65535, по умолчанию 8080
//	DATABASE_URL  — обязательна
//	LOG_LEVEL     — debug, info, warn или error; по умолчанию info
//	SHUTDOWN_TIMEOUT — time.Duration ("15s", "1m"), по умолчанию 10s
//
// Ошибки не обрываются на первой: Load проверяет всё и возвращает их вместе
// через errors.Join, чтобы при запуске было видно все проблемы сразу.
// Каждая ошибка упоминает имя переменной.
package envconfig

import "time"

type Config struct {
	Port            int
	DatabaseURL     string
	LogLevel        string
	ShutdownTimeout time.Duration
}

func Load(getenv func(string) string) (Config, error) {
	panic("TODO: реализуйте")
}
