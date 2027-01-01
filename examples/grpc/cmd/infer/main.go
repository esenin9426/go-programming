// Команда infer — клиент к inferd.
//
//	export INFERENCE_API_KEY=dev-key
//	go run ./examples/grpc/cmd/infer complete "Что такое gRPC?"
//	go run ./examples/grpc/cmd/infer stream "Расскажи про HTTP/2"
//	go run ./examples/grpc/cmd/infer chat          # строки из stdin, ответы в stdout
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/grpc/inference"
)

func main() {
	addr := flag.String("addr", "localhost:9090", "адрес сервера")
	timeout := flag.Duration("timeout", 2*time.Minute, "дедлайн вызова")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "использование: infer [флаги] complete|stream|chat [текст]")
		os.Exit(2)
	}

	conn, err := grpc.NewClient(*addr, // соединение устанавливается лениво, при первом вызове
		grpc.WithTransportCredentials(insecure.NewCredentials()), // в продакшене — credentials.NewTLS
		grpc.WithPerRPCCredentials(inference.BearerToken{Token: os.Getenv("INFERENCE_API_KEY"), Insecure: true}),
		grpc.WithDefaultServiceConfig(inference.RetryServiceConfig),
		grpc.WithDisableServiceConfig(), // не ждать TXT-запись в DNS, конфигурация своя

	)
	if err != nil {
		fail(err)
	}
	defer conn.Close()
	c := inferencev1.NewInferenceServiceClient(conn)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt) // Ctrl+C отменяет вызов на сервере
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	prompt := strings.Join(flag.Args()[1:], " ")
	switch flag.Arg(0) {
	case "complete":
		resp, err := c.Complete(ctx, &inferencev1.CompleteRequest{Prompt: prompt})
		if err != nil {
			fail(err)
		}
		fmt.Println(resp.GetText())
		fmt.Fprintf(os.Stderr, "токены: %d+%d, %v\n", resp.GetUsage().GetPromptTokens(),
			resp.GetUsage().GetCompletionTokens(), resp.GetLatency().AsDuration())
	case "stream":
		stream, err := c.StreamComplete(ctx, &inferencev1.StreamCompleteRequest{Prompt: prompt})
		if err != nil {
			fail(err)
		}
		for {
			msg, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				fail(err)
			}
			if tok, ok := msg.GetEvent().(*inferencev1.StreamCompleteResponse_Token); ok {
				fmt.Print(tok.Token)
			}
		}
		fmt.Println()
	case "chat":
		chat(ctx, c)
	default:
		fail(fmt.Errorf("неизвестная команда %q", flag.Arg(0)))
	}
}

// chat — двунаправленный стрим: одна горутина читает stdin и отправляет,
// основная принимает ответы.
func chat(ctx context.Context, c inferencev1.InferenceServiceClient) {
	stream, err := c.Chat(ctx)
	if err != nil {
		fail(err)
	}
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			if err := stream.Send(&inferencev1.ChatRequest{Text: sc.Text()}); err != nil {
				return
			}
		}
		_ = stream.CloseSend() // конец ввода — конец разговора
	}()
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			fail(err)
		}
		fmt.Printf("[%s] %s\n", msg.GetRole(), msg.GetText())
	}
}

func fail(err error) {
	if st, ok := status.FromError(err); ok {
		fmt.Fprintf(os.Stderr, "ошибка %s: %s\n", st.Code(), st.Message())
	} else {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(1)
}
