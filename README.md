# CourtListener MCP Server

A Model Context Protocol (MCP) server that provides tools for searching and analyzing legal cases through the CourtListener API.

## Features

- **Legal Case Search**: Search cases by citation, case name, court, judge, and date ranges
- **Citation Verification**: Validate legal citations and detect potential hallucinations
- **Opinion Text Retrieval**: Get full text of legal opinions with HTML or plain text output
- **Case Analysis Tools**: Extract citations, analyze case name discrepancies, and verify assertions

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

- `search_cases` - Search for legal cases
- `get_case_details` - Get detailed case metadata
- `get_opinion_text` - Retrieve opinion text
- `get_complete_case` - Get all opinions from a case
- `list_opinions` - List opinion IDs in a cluster
- `validate_citations` - Parse and validate citations
- `hallucination_check` - Verify citation accuracy and detect discrepancies

## Requirements

- Go 1.21 or later
- CourtListener API token (free registration at courtlistener.com)

## License

This project is provided as-is for educational and research purposes.