# Hermes Logger

*Named after Hermes, the Greek messenger god, known for his swift delivery of messages between the divine and mortal worlds. Just as Hermes carried important communications across realms, this library carries your application's logs with speed and precision across all your microservices.*

A standardized logging library for all CoTrip microservices, built on top of Uber's [Zap](https://github.com/uber-go/zap).

## 🎯 Características

- **Interface Abstrata**: Permite troca da implementação sem mudar código dos serviços
- **Logging Estruturado**: Suporte a campos estruturados para melhor análise
- **Context-Aware**: Integração automática com contexto (request ID, user ID, etc.)
- **Configurável**: Diferentes níveis e configurações por ambiente
- **Performance**: Baseado no Zap, uma das bibliotecas mais rápidas de Go
- **Padronização**: Interface consistente em todos os serviços CoTrip

## 🚀 Instalação

```bash
go get github.com/cotrip-ai/logger
```

## 📖 Uso Básico

### Logger Simples

```go
package main

import (
    "github.com/cotrip-ai/logger"
)

func main() {
    log := logger.NewDefault("my-service")
    
    log.Info("Service started", 
        logger.String("port", "8080"),
        logger.Int("workers", 4),
    )
    
    log.Error("Database connection failed", 
        logger.Error(err),
        logger.String("host", "localhost"),
    )
}
```

### Logger com Configuração Personalizada

```go
config := logger.Config{
    Level:       logger.InfoLevel,
    Environment: "production",
    Service:     "payment-service",
    Version:     "v1.2.3",
}

log, err := logger.New(config)
if err != nil {
    panic(err)
}

log.Info("Payment processed", 
    logger.String("payment_id", "pay_123"),
    logger.Float64("amount", 99.99),
)
```

### Logging Contextual

```go
import "context"

// Adicionar informações ao contexto
ctx := logger.WithRequestID(context.Background(), "req-abc-123")
ctx = logger.WithUserID(ctx, "user-456")

// Logger automaticamente inclui informações do contexto
log.WithContext(ctx).Info("Processing user request")
// Output: INFO Processing user request {"request_id": "req-abc-123", "user_id": "user-456"}
```

### Subsistemas com Named Loggers

```go
log := logger.NewDefault("api-gateway")

// Criar loggers específicos para subsistemas
dbLogger := log.Named("database")
authLogger := log.Named("auth")

dbLogger.Info("Connection established")     // [api-gateway.database] Connection established
authLogger.Warn("Invalid token received")  // [api-gateway.auth] Invalid token received
```

## 📊 Níveis de Log

- `DebugLevel`: Informações detalhadas para debugging
- `InfoLevel`: Informações gerais sobre o funcionamento
- `WarnLevel`: Situações que merecem atenção mas não são erros
- `ErrorLevel`: Erros que não param a aplicação
- `FatalLevel`: Erros graves que param a aplicação

```go
log.Debug("Detailed info", logger.Any("data", complexObject))
log.Info("Normal operation")
log.Warn("Something unusual happened", logger.String("reason", "timeout"))
log.Error("Failed to process", logger.Error(err))
log.Fatal("Cannot continue", logger.Error(criticalErr)) // Calls os.Exit(1)
```

## 🔧 Campos Estruturados

### Tipos Suportados

```go
logger.String("key", "value")           // String
logger.Int("count", 42)                 // Integer  
logger.Float64("price", 99.99)          // Float
logger.Bool("enabled", true)            // Boolean
logger.Error(err)                       // Error (key="error")
logger.Duration("elapsed", time.Since(start)) // Duration
logger.Any("data", complexStruct)       // Any type
```

### Exemplo Completo

```go
log.Info("Order processed successfully",
    logger.String("order_id", "ord_123"),
    logger.String("user_id", "user_456"), 
    logger.Float64("amount", 149.99),
    logger.Int("items_count", 3),
    logger.Bool("is_premium", true),
    logger.Duration("processing_time", time.Since(start)),
    logger.Any("metadata", orderMetadata),
)
```

## 🌍 Configuração por Ambiente

### Desenvolvimento
- Logs coloridos e legíveis
- Nível DEBUG habilitado
- Stack traces completos

### Produção  
- Logs em JSON estruturado
- Nível INFO (ou superior)
- Otimizado para performance

```go
// Automaticamente detecta ambiente via GO_ENV
log := logger.NewDefault("service-name")

// Ou configure explicitamente
config := logger.Config{
    Level:       logger.InfoLevel,
    Environment: os.Getenv("GO_ENV"), // "development" ou "production"
    Service:     "payment-service",
    Version:     os.Getenv("SERVICE_VERSION"),
}
```

## 📝 Variáveis de Ambiente

| Variável | Descrição | Padrão |
|----------|-----------|---------|
| `GO_ENV` | Ambiente (development/production) | `development` |
| `SERVICE_VERSION` | Versão do serviço | `dev` |
| `LOG_LEVEL` | Nível de log (debug/info/warn/error) | `info` |

## 🔄 Integração com HTTP Middleware

```go
func LoggingMiddleware(log logger.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        // Adicionar request ID ao contexto
        requestID := generateRequestID()
        ctx := logger.WithRequestID(c.Request.Context(), requestID)
        c.Request = c.Request.WithContext(ctx)
        
        // Log da request
        log.WithContext(ctx).Info("Request started",
            logger.String("method", c.Request.Method),
            logger.String("path", c.Request.URL.Path),
        )
        
        c.Next()
        
        // Log da response
        log.WithContext(ctx).Info("Request completed",
            logger.Int("status", c.Writer.Status()),
            logger.Duration("duration", time.Since(start)),
        )
    }
}
```

## 🔍 Observabilidade

### Correlação de Logs

```go
// Todos os logs em uma request terão o mesmo request_id
ctx := logger.WithRequestID(context.Background(), "req-123")

log.WithContext(ctx).Info("Started processing")
// [INFO] Started processing {"request_id": "req-123", ...}

processOrder(ctx, order)
// Dentro de processOrder:
log.WithContext(ctx).Info("Order validated") 
// [INFO] Order validated {"request_id": "req-123", ...}
```

### Structured Queries

Com logs estruturados, você pode fazer queries poderosas:

```bash
# Buscar erros de pagamento nos últimos 5 minutos
jq 'select(.level=="ERROR" and .service=="payment-service" and .timestamp > "2023-01-01T10:00:00")' logs.json

# Contar requests por usuário
jq -r '.user_id' logs.json | sort | uniq -c
```

## 🧪 Testes

```go
func TestMyHandler(t *testing.T) {
    // Use logger padrão para testes
    log := logger.NewDefault("test")
    
    handler := NewMyHandler(log)
    
    // Logger será usado normalmente nos testes
    // mas você pode verificar logs se necessário
}
```

## 🚨 Boas Práticas

### ✅ Faça

- Use campos estruturados ao invés de interpolação
- Inclua contexto relevante nos logs  
- Use níveis apropriados (não loggue tudo como ERROR)
- Adicione request/correlation IDs
- Mantenha mensagens concisas mas informativas

```go
// ✅ Bom
log.Error("Failed to process payment", 
    logger.String("payment_id", paymentID),
    logger.String("user_id", userID),
    logger.Error(err),
)

// ✅ Bom  
log.Info("Payment processed successfully",
    logger.String("payment_id", "pay_123"),
    logger.Duration("processing_time", elapsed),
)
```

### ❌ Evite

- String formatting em logs estruturados
- Logs excessivos em hot paths
- Informações sensíveis (senhas, tokens, etc.)
- Logs muito verbosos em produção

```go
// ❌ Ruim - usa formatting ao invés de campos estruturados
log.Info(fmt.Sprintf("User %s made payment of $%.2f", userID, amount))

// ❌ Ruim - informação sensível
log.Debug("Auth header", logger.String("authorization", authHeader))

// ❌ Ruim - muito verboso
log.Info("About to call database")
log.Info("Preparing SQL query")  
log.Info("Executing query")
log.Info("Got results from database")
```

## 📚 Exemplos Avançados

### Logger para diferentes componentes

```go
type OrderService struct {
    log    logger.Logger
    db     *sql.DB
    events EventPublisher
}

func NewOrderService(log logger.Logger, db *sql.DB) *OrderService {
    return &OrderService{
        log:    log.Named("order-service"), // Adiciona namespace
        db:     db,
        events: NewEventPublisher(log.Named("events")),
    }
}

func (s *OrderService) CreateOrder(ctx context.Context, order Order) error {
    // Logger já tem contexto + namespace
    s.log.WithContext(ctx).Info("Creating order",
        logger.String("user_id", order.UserID),
        logger.Float64("amount", order.Amount),
    )
    
    if err := s.validateOrder(order); err != nil {
        s.log.WithContext(ctx).Error("Order validation failed",
            logger.Error(err),
            logger.Any("order", order),
        )
        return err
    }
    
    // ... resto da implementação
}
```

### Performance Monitoring

```go
func (s *Service) ProcessLargeFile(ctx context.Context, filename string) error {
    log := s.log.WithContext(ctx).With(
        logger.String("filename", filename),
        logger.String("operation", "process_file"),
    )
    
    start := time.Now()
    defer func() {
        log.Info("File processing completed",
            logger.Duration("total_duration", time.Since(start)),
        )
    }()
    
    log.Info("Starting file processing")
    
    // Processar arquivo...
    
    return nil
}
```

## 🤝 Contribuição

1. Fork o repositório
2. Crie uma feature branch
3. Adicione testes para novas funcionalidades  
4. Rode os testes: `go test ./...`
5. Submeta um Pull Request

## 📄 Licença

MIT License - veja o arquivo [LICENSE](LICENSE) para detalhes.

## 🔗 Links Relacionados

- [Zap Logger](https://github.com/uber-go/zap) - Biblioteca base
- [Structured Logging](https://www.honeycomb.io/blog/structured-logging-and-your-team/) - Boas práticas
- [12-Factor App Logs](https://12factor.net/logs) - Metodologia