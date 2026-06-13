cmake_minimum_required(VERSION 3.20)
project(neoassist
    VERSION 0.596.46
    DESCRIPTION "Smart cross-platform terminal assistant for developers"
    LANGUAGES NONE
)

# Custom target for building the Go binary
set(BINARY_NAME "neoassist")

# Detect OS and architecture
if(WIN32)
    set(GOOS "windows")
    set(BINARY_EXT ".exe")
elseif(APPLE)
    set(GOOS "darwin")
    set(BINARY_EXT "")
else()
    set(GOOS "linux")
    set(BINARY_EXT "")
endif()

if(CMAKE_SYSTEM_PROCESSOR MATCHES "aarch64|ARM64|arm64")
    set(GOARCH "arm64")
elseif(CMAKE_SYSTEM_PROCESSOR MATCHES "x86_64|AMD64|amd64")
    set(GOARCH "amd64")
else()
    set(GOARCH "amd64")
endif()

set(OUTPUT_NAME "${BINARY_NAME}-${GOOS}-${GOARCH}${BINARY_EXT}")

# Read version from .version file
file(READ "${CMAKE_SOURCE_DIR}/.version" VERSION_RAW)
string(STRIP "${VERSION_RAW}" VERSION_STR)

# Resolve git commit
execute_process(
    COMMAND git rev-parse --short HEAD
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    OUTPUT_VARIABLE GIT_COMMIT
    OUTPUT_STRIP_TRAILING_WHITESPACE
    ERROR_QUIET
)
if(NOT GIT_COMMIT)
    set(GIT_COMMIT "unknown")
endif()

# Build ldflags
set(LDFLAGS "-s -w")
set(LDFLAGS "${LDFLAGS} -X 'main.Version=${VERSION_STR}'")
set(LDFLAGS "${LDFLAGS} -X 'main.Commit=${GIT_COMMIT}'")
set(LDFLAGS "${LDFLAGS} -X 'main.PublisherName=rkriad585'")
set(LDFLAGS "${LDFLAGS} -X 'main.PublisherEmail=rkriad585@gmail.com'")

# Build target
add_custom_target(build
    COMMAND ${CMAKE_COMMAND} -E make_directory "${CMAKE_BINARY_DIR}/bin"
    COMMAND go build -trimpath -ldflags "${LDFLAGS}" -o "${CMAKE_BINARY_DIR}/bin/${OUTPUT_NAME}" ./cmd/neoassist
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    COMMENT "Building ${OUTPUT_NAME}"
)

# Test target
add_custom_target(test
    COMMAND go test ./...
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    COMMENT "Running tests"
)

# Format target
add_custom_target(format
    COMMAND gofmt -w cmd internal providers
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    COMMENT "Formatting Go source"
)

# Clean target
add_custom_target(clean
    COMMAND ${CMAKE_COMMAND} -E remove_directory "${CMAKE_BINARY_DIR}/bin"
    COMMAND ${CMAKE_COMMAND} -E remove "${CMAKE_SOURCE_DIR}/neoassist" "${CMAKE_SOURCE_DIR}/neoassist.exe"
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    COMMENT "Cleaning build artifacts"
)
