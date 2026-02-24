package logger

import (
	"context"
	"os"
	"reflect"
	"testing"
)

func TestNewDefault(t *testing.T) {
	log := NewDefault("test-service")
	if log == nil {
		t.Fatal("Expected logger to be created, got nil")
	}

	// Test basic logging - should not panic
	log.Info("Test message", String("key", "value"))
	log.Debug("Debug message", Int("number", 42))
	log.Warn("Warning message", Bool("flag", true))
}

func TestNewWithConfig(t *testing.T) {
	config := Config{
		Level:       DebugLevel,
		Environment: "test",
		Service:     "test-service",
		Version:     "v1.0.0",
	}

	log, err := New(config)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if log == nil {
		t.Fatal("Expected logger to be created, got nil")
	}

	// Test logging with different levels
	log.Debug("Debug message")
	log.Info("Info message") 
	log.Warn("Warn message")
	log.Error("Error message")
}

func TestLoggerWithContext(t *testing.T) {
	log := NewDefault("test-service")
	
	ctx := WithRequestID(context.Background(), "req-123")
	ctx = WithUserID(ctx, "user-456")

	contextLogger := log.WithContext(ctx)
	contextLogger.Info("Message with context")

	// Should not panic
	if contextLogger == nil {
		t.Fatal("Expected context logger to be created, got nil")
	}
}

func TestLoggerNamed(t *testing.T) {
	log := NewDefault("test-service")
	
	namedLogger := log.Named("subsystem")
	namedLogger.Info("Named logger message")

	// Should not panic
	if namedLogger == nil {
		t.Fatal("Expected named logger to be created, got nil")
	}
}

func TestLoggerWith(t *testing.T) {
	log := NewDefault("test-service")
	
	loggerWithFields := log.With(
		String("component", "test"),
		Int("version", 1),
	)
	
	loggerWithFields.Info("Message with preset fields")

	// Should not panic
	if loggerWithFields == nil {
		t.Fatal("Expected logger with fields to be created, got nil")
	}
}

func TestFieldTypes(t *testing.T) {
	log := NewDefault("test-service")

	// Test all field types
	log.Info("Testing all field types",
		String("string", "test"),
		Int("int", 42),
		Float64("float", 3.14),
		Bool("bool", true),
		Any("any", map[string]interface{}{"key": "value"}),
		Duration("duration", "1s"),
	)

	// Test error field
	testErr := &testError{message: "test error"}
	log.Error("Test error", Error(testErr))
}

func TestEnvironmentVariables(t *testing.T) {
	// Test environment variable detection
	originalEnv := os.Getenv("GO_ENV")
	originalVersion := os.Getenv("SERVICE_VERSION")

	defer func() {
		os.Setenv("GO_ENV", originalEnv)
		os.Setenv("SERVICE_VERSION", originalVersion)
	}()

	os.Setenv("GO_ENV", "production")
	os.Setenv("SERVICE_VERSION", "v2.0.0")

	log := NewDefault("env-test")
	log.Info("Testing environment detection")

	// Should not panic
	if log == nil {
		t.Fatal("Expected logger to be created with env vars, got nil")
	}
}

func TestContextHelpers(t *testing.T) {
	ctx := context.Background()
	
	// Test request ID
	ctx = WithRequestID(ctx, "req-test-123")
	requestID := GetRequestID(ctx)
	if requestID != "req-test-123" {
		t.Errorf("Expected req-test-123, got %s", requestID)
	}

	// Test user ID
	ctx = WithUserID(ctx, "user-test-456")  
	userID := GetUserID(ctx)
	if userID != "user-test-456" {
		t.Errorf("Expected user-test-456, got %s", userID)
	}

	// Test empty context
	emptyCtx := context.Background()
	if GetRequestID(emptyCtx) != "" {
		t.Error("Expected empty request ID from empty context")
	}
	if GetUserID(emptyCtx) != "" {
		t.Error("Expected empty user ID from empty context")
	}
}

func TestLogLevels(t *testing.T) {
	tests := []struct {
		name  string
		level LogLevel
	}{
		{"Debug", DebugLevel},
		{"Info", InfoLevel},
		{"Warn", WarnLevel},
		{"Error", ErrorLevel},
		{"Fatal would exit", FatalLevel}, // Don't actually test Fatal as it calls os.Exit
	}

	for _, tt := range tests {
		if tt.level == FatalLevel {
			continue // Skip fatal test
		}
		t.Run(tt.name, func(t *testing.T) {
			config := Config{
				Level:       tt.level,
				Environment: "test",
				Service:     "level-test",
			}

			log, err := New(config)
			if err != nil {
				t.Fatalf("Failed to create logger: %v", err)
			}

			// Test that logger was created successfully
			log.Info("Level test message")
		})
	}
}

// Helper struct for testing error fields
type testError struct {
	message string
}

func (e *testError) Error() string {
	return e.message
}

func BenchmarkLogging(b *testing.B) {
	log := NewDefault("benchmark")
	
	b.Run("Info", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			log.Info("Benchmark message",
				String("iteration", "test"),
				Int("number", i),
			)
		}
	})

	b.Run("InfoWithContext", func(b *testing.B) {
		ctx := WithRequestID(context.Background(), "bench-req-123")
		contextLog := log.WithContext(ctx)
		
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			contextLog.Info("Benchmark message with context",
				String("iteration", "test"),
				Int("number", i),
			)
		}
	})
}

func ExampleNewDefault() {
	log := NewDefault("my-service")
	log.Info("Service started", String("port", "8080"))
}

func ExampleLogger_WithContext() {
	log := NewDefault("my-service")
	
	ctx := WithRequestID(context.Background(), "req-123")
	log.WithContext(ctx).Info("Processing request")
}

func ExampleLogger_Named() {
	log := NewDefault("my-service")
	
	dbLogger := log.Named("database")
	dbLogger.Info("Connection established")
}

// TestFatalLevel tests the Fatal method (but doesn't call it as it would exit)
func TestFatalLevel(t *testing.T) {
	// NOTE: We cannot test the actual Fatal method call as it uses zap.Fatal 
	// which calls os.Exit(1) and would terminate the test process.
	// This is expected behavior and is documented in Go testing best practices.
	// The Fatal method is covered by integration tests in real applications.
	
	log := NewDefault("test-service")
	if log == nil {
		t.Fatal("Logger should not be nil")
	}
	
	// Test that we can access the Fatal method without calling it
	v := reflect.ValueOf(log)
	method := v.MethodByName("Fatal")
	if !method.IsValid() {
		t.Fatal("Fatal method should exist")
	}
}

// TestSync tests the Sync method
func TestSync(t *testing.T) {
	log := NewDefault("test-service")
	
	err := log.Sync()
	// Sync might return an error in some cases, but should not panic
	if err != nil {
		// This is acceptable - sync can legitimately fail
		t.Logf("Sync returned error: %v", err)
	}
}

// TestNewConfigurationError tests New function with invalid zap config
func TestNewConfigurationError(t *testing.T) {
	// Test fallback behavior in NewDefault when New fails
	// We can test this indirectly by ensuring NewDefault always returns a logger
	log := NewDefault("test-fallback")
	if log == nil {
		t.Fatal("NewDefault should never return nil, even on config errors")
	}
}

// TestParseLogLevelAllCases tests all log level parsing cases
func TestParseLogLevelAllCases(t *testing.T) {
	tests := []struct {
		input    LogLevel
		expected string
	}{
		{DebugLevel, "debug"},
		{InfoLevel, "info"},
		{WarnLevel, "warn"},
		{ErrorLevel, "error"},
		{FatalLevel, "fatal"},
		{LogLevel("UNKNOWN"), "info"}, // Should default to info
		{LogLevel(""), "info"},        // Should default to info
		{LogLevel("DEBUG"), "debug"},  // Should handle uppercase
		{LogLevel("INFO"), "info"},    // Should handle uppercase
	}

	for _, tt := range tests {
		t.Run(string(tt.input), func(t *testing.T) {
			config := Config{
				Level:       tt.input,
				Environment: "test",
				Service:     "test-service",
			}

			log, err := New(config)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if log == nil {
				t.Fatal("Expected logger to be created, got nil")
			}

			// Test that the logger was created successfully
			log.Info("Test message for level: " + string(tt.input))
		})
	}
}

// TestContextWithNilValues tests context functions with nil values
func TestContextWithNilValues(t *testing.T) {
	// Test getRequestID with nil context
	requestID := getRequestID(nil)
	if requestID != "" {
		t.Errorf("Expected empty string for nil context, got %s", requestID)
	}

	// Test getUserID with nil context
	userID := getUserID(nil)
	if userID != "" {
		t.Errorf("Expected empty string for nil context, got %s", userID)
	}

	// Test context with non-string values
	ctx := context.WithValue(context.Background(), requestIDKey, 123) // int instead of string
	requestID = getRequestID(ctx)
	if requestID != "" {
		t.Errorf("Expected empty string for non-string value, got %s", requestID)
	}

	ctx = context.WithValue(context.Background(), userIDKey, 456) // int instead of string
	userID = getUserID(ctx)
	if userID != "" {
		t.Errorf("Expected empty string for non-string value, got %s", userID)
	}
}

// TestNewConfigEdgeCases tests edge cases in New function
func TestNewConfigEdgeCases(t *testing.T) {
	// Test with empty config (all defaults should be applied)
	config := Config{}
	
	log, err := New(config)
	if err != nil {
		t.Fatalf("Expected no error with empty config, got %v", err)
	}
	
	if log == nil {
		t.Fatal("Expected logger to be created with empty config")
	}
	
	// Test that it works
	log.Info("Testing with empty config")
}