package inference

// RetryServiceConfig — политика повторов на стороне клиента в формате
// service config: grpc-go сам повторит вызов, если сервер ответил
// UNAVAILABLE (модель перегружена, под перезапускается). Повторы безопасны
// только для идемпотентных методов, поэтому они перечислены явно.
//
//	grpc.NewClient(addr, grpc.WithDefaultServiceConfig(inference.RetryServiceConfig), ...)
const RetryServiceConfig = `{
  "methodConfig": [{
    "name": [{"service": "inference.v1.InferenceService", "method": "Complete"}],
    "timeout": "30s",
    "retryPolicy": {
      "maxAttempts": 4,
      "initialBackoff": "0.1s",
      "maxBackoff": "2s",
      "backoffMultiplier": 2,
      "retryableStatusCodes": ["UNAVAILABLE"]
    }
  }]
}`
