//go:build !solution

// Упражнение: код с таймерами, который проверяется через testing/synctest.
//
// Heartbeat(ctx, interval, beat) вызывает beat() каждые interval, пока не
// отменён ctx, и возвращает ctx.Err(). Требования:
//
//   - первый вызов — через interval после старта, а не сразу;
//   - если beat вернул ошибку, Heartbeat повторяет попытку через interval/4
//     (не реже), но не больше 3 повторов подряд; после 4 неудач подряд
//     возвращает ErrDead, обёрнутую вместе с последней ошибкой beat
//     (errors.Is должен находить обе);
//   - после успешного вызова счётчик неудач сбрасывается, и следующий
//     вызов снова через interval;
//   - используйте time.NewTimer или time.Ticker и select с ctx.Done():
//     никакого time.Sleep без возможности отмены.
//
// Тесты живут часы фальшивого времени и выполняются мгновенно.
package heartbeat

import (
	"context"
	"errors"
	"time"
)

var ErrDead = errors.New("heartbeat: сервис не отвечает")

func Heartbeat(ctx context.Context, interval time.Duration, beat func() error) error {
	panic("TODO: реализуйте")
}
