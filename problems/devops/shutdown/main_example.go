package shutdown

// Пример main для реального сервиса:
//
//	func main() {
//		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
//		defer stop()
//		ln, err := net.Listen("tcp", ":8080")
//		if err != nil {
//			log.Fatal(err)
//		}
//		if err := shutdown.Run(ctx, ln, mux, 25*time.Second); err != nil {
//			log.Fatal(err)
//		}
//	}
