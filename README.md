# CourtListener MCP Server

A Model Context Protocol (MCP) server that provides tools for searching and analyzing legal cases through the CourtListener API.

## Features

- **Citation Network Analysis**: NEW! Get forward and reverse citations with automatic pagination, multi-opinion aggregation, and human-friendly input
- **Citation Lookup API**: Uses CourtListener's Citation Lookup API powered by Eyecite for accurate citation parsing and resolution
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

- `get_citation_network` - NEW! Get forward citations (cases cited by this case) with complete pagination and multi-opinion aggregation
- `get_opinions_cited` - NEW! Get reverse citations (cases that cite this case) with complete pagination and multi-opinion aggregation
- `citation_lookup` - Look up citations using CourtListener's Citation Lookup API powered by Eyecite
- `search_cases` - Search for legal cases
- `get_case_details` - Get detailed case metadata
- `get_opinion_text` - Retrieve opinion text
- `get_complete_case` - Get all opinions from a case
- `list_opinions` - List opinion IDs in a cluster
- `validate_citations` - Parse and validate citations
- `hallucination_check` - Verify citation accuracy and detect discrepancies (now uses citation lookup API)

#### Citation Network Tools (Human-Centric Design)

The citation network tools accept natural legal references:

```json
// Using legal citations (preferred)
{"citation": "Miranda v. Arizona, 384 U.S. 436"}

// Using case names
{"case_name": "Brown v. Board of Education"}

// Advanced: Direct IDs (for power users)
{"opinion_id": 8750210}
{"cluster_id": 4471972}
```

**Multi-Opinion Aggregation**: When a case has multiple opinions (majority, dissent, concurrence), the tools automatically:
- Process ALL opinions in the case cluster
- Aggregate citation counts across all opinions
- Sum citation frequencies (e.g., if Judge A cites Case X 3 times and Judge B cites Case X 4 times → result shows count: 7)

**Output Format**: Clean, simple JSON with `id` and `count` fields optimized for computational analysis:
```json
{
  "citing_case": "Miranda v. Arizona, 384 U.S. 436",
  "results": [
    {"id": 4261020, "count": 7},
    {"id": 10745608, "count": 8},
    {"id": 10782604, "count": 6}
  ]
}
```

**Key Features**:
- ✅ **Complete Data**: Automatic pagination gets ALL citations, not just first 20
- ✅ **Multi-Opinion Aggregation**: Combines citations across ALL opinions in a case for complete analysis
- ✅ **Human-Friendly**: Accept citations and case names, not database IDs
- ✅ **Computational Ready**: Raw JSON format prevents AI reformatting for mathematical/graph analysis
- ✅ **Fast**: Direct URL parsing eliminates unnecessary API calls
- ✅ **Unified**: Both tools use same underlying logic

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