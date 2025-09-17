# Claude Code Instructions for CourtListener MCP Server

## Overview
This is a Model Context Protocol (MCP) server that provides access to the CourtListener API for legal case research and fact-checking. The server implements multiple tools for searching cases, validating citations, and performing hallucination checks on legal claims.

## Key Tools and Usage

### Citation Tools
- **`citation_lookup`** - Uses CourtListener's Citation Lookup API powered by Eyecite to parse and look up citations
- **`validate_citations`** - Extract and validate citation patterns from text
- **`hallucination_check`** - Verify legal citations and analyze claims against actual case text

### Citation Network Analysis Tools (NEW!)
- **`get_citation_network`** - Get forward citations (cases cited by this case) with automatic pagination and opinion aggregation
- **`get_opinions_cited`** - Get reverse citations (cases that cite this case) with automatic pagination and opinion aggregation

**Human-Centric Design**: These tools accept natural legal language:
- Citations: `"Miranda v. Arizona, 384 U.S. 436"`
- Case names: `"Brown v. Board of Education"`
- Advanced: `opinion_id` or `cluster_id` for power users

**Multi-Opinion Aggregation**: When a case has multiple opinions (majority, dissent, concurrence), the tools:
- Process ALL opinions in the case cluster (not just the first one)
- Aggregate citation counts across all opinions
- Sum citation frequencies (e.g., if Judge A cites Case X 3 times and Judge B cites Case X 4 times → result shows count: 7)

**Output**: Clean JSON with `{id, count}` format optimized for computational/mathematical analysis:
- `id`: Opinion ID of the cited case
- `count`: Total citation frequency across ALL opinions in the citing case
- Raw JSON format to prevent reformatting by AI systems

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

### Citation Network Tools Refactoring (Latest)
- **Human-Centric Design**: Tools now accept citations and case names instead of forcing users to learn database IDs
- **Automatic Pagination**: Complete citation networks retrieved by following CourtListener's "next" links until null
- **Simplified Output**: Clean `{id, depth}` format instead of raw API data
- **Unified Architecture**: Both forward and reverse citation tools use shared logic with direction parameter
- **Performance Optimization**: Direct URL parsing eliminates unnecessary API calls

### Previous Updates
- **Citation Lookup API Integration**: Replaced broken search-based citation resolution with CourtListener's new Citation Lookup API powered by Eyecite
- **Enhanced Hallucination Checking**: Improved citation verification with better error handling and case name comparison logic
- **Preserved Legacy Logic**: Maintained existing yellow/red flagging system for case name discrepancies without introducing fuzzy matching

## Development Notes
- The server uses Go and implements the JSON-RPC 2.0 protocol
- Citation parsing handles apostrophes and quotes correctly (e.g., "patient's rights")
- Case name comparison uses word counting logic for flagging discrepancies
- All tools include proper timeout handling (6s for lookups, 15s for citation networks, 40s for opinion text)

## Design Principles Established

### The Human-Centric Tool Design Principle
> **NEVER force users to learn database IDs or internal schema.**
> **Tools must accept input in the format users naturally think about the domain.**
> **Hide complexity, expose simplicity.**

This principle applies to ALL future tool development. Always ask: "How do domain experts naturally refer to this concept?" Design the interface around that, not around the API structure.

## Citation Network Implementation Details

### Pagination Handling
```go
// Automatically follows "next" links until null
func (c *Client) FetchAllCitations(ctx context.Context, direction string, opinionID int) ([]OpinionCitation, error)
```

### Unified Architecture
```go
// Single handler for both directions
func (s *MCPServer) handleCitationNetworkUnified(id interface{}, args map[string]interface{}, direction string) *mcp.JSONRPCResponse
```

### Example Usage
```json
// Input (human-friendly)
{"citation": "Miranda v. Arizona, 384 U.S. 436"}

// Output (aggregated across all opinions)
{
  "citing_case": "Miranda v. Arizona, 384 U.S. 436",
  "results": [
    {"id": 4261020, "count": 7},
    {"id": 10745608, "count": 8},
    {"id": 10782604, "count": 6}
  ]
}
```

**Important**: The `count` field represents the total number of times that case is cited across ALL opinions in the citing case. This provides a complete view of citation strength rather than just citations from a single opinion.