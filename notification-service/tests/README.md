# Notification Service Tests

This directory contains all tests for the Notification Service.

## Test Files

- **`service_test.go`**: Unit tests for the NotificationService business logic
  - Notification creation and retrieval with one-time delivery guarantee
  - Memory management with bounded queues (1000 per provider)
  - Provider isolation (notifications don't cross-contaminate)
  - Concurrent access with RWMutex safety validation
  - Edge cases: empty provider IDs, memory limits, duplicate retrievals
- **`handler_test.go`**: Integration tests for HTTP API handlers
  - POST /notifications: Valid/invalid request payloads, status codes
  - GET /notifications/:provider_id: One-time delivery, empty responses
  - Input validation: UUID format, required fields, malformed JSON

## Running Tests

From the notification-service directory:

```bash
go test ./tests/... -v
```

Or use the project-wide test script from the root directory:

```bash
./run_tests.sh    # Linux/Mac
./run_tests.bat   # Windows
```

## Test Coverage

✅ Notification creation and storage  
✅ One-time delivery guarantee  
✅ Provider isolation  
✅ Memory management and limits  
✅ Thread safety (RWMutex)  
✅ HTTP API contract compliance  
✅ Input validation and sanitization  
✅ Concurrent access handling
