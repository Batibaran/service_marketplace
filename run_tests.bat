@echo off

echo Running tests for Service Marketplace...
echo ========================================

REM Rating Service Tests
echo.
echo 1. Running Rating Service Tests...
echo   - Service and Handler tests...
cd rating-service
go test ./tests/... -v

REM Notification Service Tests
echo.
echo 2. Running Notification Service Tests...
echo   - Service and Handler tests...
cd ../notification-service
go test ./tests/... -v

echo.
echo =========================================
echo All tests completed!
pause
