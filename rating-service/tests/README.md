# Rating Service Tests

This directory contains all tests for the Rating Service.

## Test Files

- **`service_test.go`**: Unit tests for the RatingService business logic
  - Rating creation with UUID generation and validation (1-5 range)
  - Average calculation accuracy with multiple ratings per provider
  - Mock testing for repository and notification client dependencies
  - Error handling: database failures, notification service unavailable
  - Edge cases: invalid ratings, empty provider IDs, calculation precision
- **`handler_test.go`**: Integration tests for HTTP API handlers
  - POST /ratings: Valid/invalid payloads, rating range validation
  - GET /ratings/:provider_id: Average calculation, non-existent providers
  - Input validation: UUID format, required fields, rating bounds, malformed JSON

## Running Tests

From the rating-service directory:

```bash
go test ./tests/... -v
```

Or use the project-wide test script from the root directory:

```bash
./run_tests.sh    # Linux/Mac
./run_tests.bat   # Windows
```

## Test Coverage

✅ Rating creation with validation  
✅ Average calculation accuracy  
✅ Error handling scenarios  
✅ HTTP API contract compliance  
✅ Input validation and sanitization  
✅ Database error handling  
✅ Notification integration
