package note_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/note"
)

// brokenRepo — заглушка, которая всегда возвращает ошибку. Чтобы её
// написать, не нужны ни моки, ни генераторы: достаточно реализовать
// интерфейс. Встраивание интерфейса закрывает методы, которые тест не вызывает.
type brokenRepo struct{ note.Repository }

var errDB = errors.New("соединение с БД потеряно")

func (brokenRepo) Create(context.Context, note.Note) (note.Note, error) { return note.Note{}, errDB }

func TestCreatePropagatesRepoError(t *testing.T) {
	svc := note.NewService(brokenRepo{}, time.Now)
	if _, err := svc.Create(context.Background(), "ann", "t", ""); !errors.Is(err, errDB) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateValidatesBeforeRepo(t *testing.T) {
	svc := note.NewService(brokenRepo{}, time.Now) // до хранилища дело не дойдёт
	_, err := svc.Create(context.Background(), "ann", "   ", "")
	var ve *note.ValidationError
	if !errors.As(err, &ve) || ve.Field != "title" {
		t.Fatalf("err = %v", err)
	}
}
