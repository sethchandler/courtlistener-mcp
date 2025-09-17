# Claude Code Instructions for CourtListener MCP Server

## Overview
This is a Model Context Protocol (MCP) server that provides access to the CourtListener API for legal case research and fact-checking. The server implements multiple tools for searching cases, validating citations, and performing hallucination checks on legal claims.

## Key Tools and Usage

### Citation Tools
- **`citation_lookup`** - NEW! Uses CourtListener's Citation Lookup API powered by Eyecite to parse and look up citations
- **`validate_citations`** - Extract and validate citation patterns from text
- **`hallucination_check`** - Verify legal citations and analyze claims against actual case text

### Search and Retrieval Tools
- **`search_cases`** - Search CourtListener's database with various filters
- **`get_case_details`** - Get comprehensive case metadata
- **`get_complete_case`** - Retrieve all opinions from a case
- **`get_opinion_text`** - Get specific opinion text
- **`list_opinions`** - List opinion IDs within a case cluster

## Environment Setup
Set `COURTLISTENER_TOKEN` environment variable with your CourtListener API token.

## Testing Commands
Run these commands to test functionality:
```bash
npm run lint        # Run linting (if available)
npm run typecheck   # Run type checking (if available)
go build           # Build the server
./courtlistener-mcp # Run the server
```

## Recent Major Updates
- **Citation Lookup API Integration**: Replaced broken search-based citation resolution with CourtListener's new Citation Lookup API powered by Eyecite
- **Enhanced Hallucination Checking**: Improved citation verification with better error handling and case name comparison logic
- **Preserved Legacy Logic**: Maintained existing yellow/red flagging system for case name discrepancies without introducing fuzzy matching

## Development Notes
- The server uses Go and implements the JSON-RPC 2.0 protocol
- Citation parsing handles apostrophes and quotes correctly (e.g., "patient's rights")
- Case name comparison uses word counting logic for flagging discrepancies
- All tools include proper timeout handling (6s for lookups, 40s for opinion text)