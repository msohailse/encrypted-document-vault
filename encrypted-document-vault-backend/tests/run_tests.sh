#!/bin/bash

echo "Running Encrypted Document Vault Tests"
echo "=========================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to run tests with different options
run_tests() {
    local test_dir="$1"
    local options="$2"
    
    echo -e "${YELLOW}Running tests in $test_dir with options: $options${NC}"
    
    cd "$test_dir" || exit 1
    
    # Run tests
    if go test $options ./...; then
        echo -e "${GREEN}Tests passed!${NC}"
        return 0
    else
        echo -e "${RED}Tests failed!${NC}"
        return 1
    fi
}

# Check if we're in the right directory
if [ ! -f "go.mod" ]; then
    echo -e "${RED}Error: go.mod not found. Please run this script from the backend directory.${NC}"
    exit 1
fi

# Parse command line arguments
COVERAGE=false
RACE=false
VERBOSE=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --coverage)
            COVERAGE=true
            shift
            ;;
        --race)
            RACE=true
            shift
            ;;
        --verbose)
            VERBOSE=true
            shift
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo "Options:"
            echo "  --coverage    Run tests with coverage report"
            echo "  --race        Run tests with race detection"
            echo "  --verbose     Run tests with verbose output"
            echo "  --help        Show this help message"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Build test options
TEST_OPTIONS=""
if [ "$COVERAGE" = true ]; then
    TEST_OPTIONS="$TEST_OPTIONS -cover"
fi

if [ "$RACE" = true ]; then
    TEST_OPTIONS="$TEST_OPTIONS -race"
fi

if [ "$VERBOSE" = true ]; then
    TEST_OPTIONS="$TEST_OPTIONS -v"
fi

echo ""
echo "Test Categories:"
echo "==================="
echo "Encryption/Decryption Tests"
echo "User Authentication Tests" 
echo "File Repository Tests"
echo "Share Repository Tests"
echo "Abstract Repository Tests"
echo ""

# Run tests in the tests directory
echo "Starting test execution..."
echo ""

if run_tests "tests" "$TEST_OPTIONS"; then
    echo ""
    echo -e "${GREEN}All tests completed successfully!${NC}"
    
    if [ "$COVERAGE" = true ]; then
        echo ""
        echo "Coverage Report:"
        echo "=================="
        go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
        rm -f coverage.out
    fi
else
    echo ""
    echo -e "${RED}Some tests failed. Please check the output above.${NC}"
    exit 1
fi

echo ""
echo "Test execution completed!" 