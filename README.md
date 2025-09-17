# CourtListener MCP Server

A Model Context Protocol (MCP) server that provides tools for searching and analyzing legal cases through the CourtListener API.

## Features

- **Citation Lookup API**: NEW! Uses CourtListener's Citation Lookup API powered by Eyecite for accurate citation parsing and resolution
- **Legal Case Search**: Search cases by citation, case name, court, judge, and date ranges
- **Citation Verification**: Validate legal citations and detect potential hallucinations
- **Opinion Text Retrieval**: Get full text of legal opinions with HTML or plain text output
- **Case Analysis Tools**: Extract citations, analyze case name discrepancies, and verify assertions

## Performance & Reliability Features

- **Context-aware timeouts**: 6s validation, 12s search/metadata, 40s opinion text operations
- **Graceful shutdown**: Proper signal handling for SIGINT/SIGTERM
- **Connection pooling**: Optimized HTTP client with persistent connections and HTTP/2
- **Regex caching**: Pre-compiled patterns for high-performance text processing
- **Modular architecture**: Clean interfaces ready for expansion

## Security Features

- Input validation with size limits to prevent memory exhaustion attacks
- ID range validation to prevent API abuse
- Safety limits on search results
- Enhanced case name matching with discrepancy detection

## Installation

1. Set your CourtListener API token:
   ```bash
   export COURTLISTENER_TOKEN="your_api_token_here"
   ```

2. Run the server:
   ```bash
   go run main.go
   ```

## Usage

This server implements the MCP protocol and communicates via JSON-RPC over stdin/stdout. It's designed to be used with MCP-compatible clients.

### Available Tools

- `citation_lookup` - NEW! Look up citations using CourtListener's Citation Lookup API powered by Eyecite
- `search_cases` - Search for legal cases
- `get_case_details` - Get detailed case metadata
- `get_opinion_text` - Retrieve opinion text
- `get_complete_case` - Get all opinions from a case
- `list_opinions` - List opinion IDs in a cluster
- `validate_citations` - Parse and validate citations
- `hallucination_check` - Verify citation accuracy and detect discrepancies (now uses citation lookup API)

## Architecture

The server features a clean, modular architecture designed for performance and expansion:

- **Interface-based design**: `CourtListenerAPI` interface enables testing and alternative implementations
- **Organized codebase**: Text processing utilities in `internal/textutils/` package
- **Performance optimizations**: Cached regex patterns, HTTP/2 with connection pooling
- **Foundation ready**: Architecture supports expansion from 7 to 25+ tools

## Requirements

- Go 1.21 or later
- CourtListener API token (free registration at courtlistener.com)

## Development

### Building
```bash
go build -o courtlistener-mcp
```

### Running Tests
```bash
go test ./...
```

### Project Structure
```
courtlistener-mcp/
├── main.go                    # MCP server and request handlers
├── courtlistener/            # CourtListener API client
│   ├── client.go             # HTTP client with connection pooling
│   └── types.go              # API response structures
├── internal/textutils/       # Text processing utilities
│   ├── extractors.go         # Citation and case name extraction
│   └── html.go               # HTML cleaning utilities
└── mcp/                      # MCP protocol definitions
    └── types.go              # MCP protocol types
```

## License

This project is provided as-is for educational and research purposes.