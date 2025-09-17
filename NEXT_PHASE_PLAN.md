# CourtListener MCP: Next Phase Development Plan

## Current Status
We have successfully implemented a working CourtListener MCP server with 8 core tools:
- `citation_lookup` - Uses CourtListener's Citation Lookup API powered by Eyecite
- `search_cases` - Search for legal cases with various filters
- `get_case_details` - Get detailed case metadata
- `get_opinion_text` - Retrieve opinion text
- `get_complete_case` - Get all opinions from a case
- `list_opinions` - List opinion IDs in a cluster
- `validate_citations` - Parse and validate citations
- `hallucination_check` - Verify citation accuracy (uses citation lookup API)

## What We Learned from Blake's Repository

### Good Ideas to Adopt:
1. **Citation Network Analysis** - Understanding how cases cite each other is crucial for legal research
2. **Raw Data Approach** - Return structured data that AI can analyze rather than pre-generated analysis
3. **Comprehensive Court/Judge Metadata** - Context about courts and judges affects case interpretation
4. **Better Error Handling** - More informative error messages with suggestions
5. **Rate Limiting** - Prevent API abuse and respect CourtListener's limits

### What to Avoid:
1. **AI Analysis Tools** - We prefer using our own AI rather than relying on their analysis
2. **Specific Visualization Tools** - We want raw data, not pre-generated graphics
3. **Over-complexity** - Keep tools focused and modular

## Immediate Next Phase: Priority Tools

### 1. `get_citation_network` (HIGH PRIORITY)
**Purpose**: Analyze citation relationships between cases
**API Endpoint**: `/opinions-cited/`
**Implementation**:
- Takes opinion ID or cluster ID as input
- Returns structured data about what cases this opinion cites
- Includes metadata about citation context and importance

### 2. `get_opinions_cited` (HIGH PRIORITY)
**Purpose**: Reverse citation analysis - what cites this case
**API Endpoint**: `/opinions-cited/` with reverse lookup
**Implementation**:
- Takes opinion ID or cluster ID as input
- Returns cases that cite the target case
- Provides citation impact analysis data

## Key Websites for Implementation Guidance

### CourtListener API Documentation
- **Main API Docs**: https://www.courtlistener.com/api/rest/v4/
- **Citation Lookup API**: https://www.courtlistener.com/help/api/citation-lookup/
- **Opinions Cited Endpoint**: https://www.courtlistener.com/api/rest/v4/opinions-cited/
- **API Authentication**: https://www.courtlistener.com/help/api/authentication/

### Blake's Repository (for reference, not copying)
- **Main Repo**: https://github.com/blakeox/courtlistener-mcp
- **TypeScript Implementation**: https://github.com/blakeox/courtlistener-mcp/blob/main/src/courtlistener.ts
- **README with Tool List**: https://github.com/blakeox/courtlistener-mcp/blob/main/README.md

### MCP Protocol Documentation
- **MCP Specification**: https://modelcontextprotocol.io/
- **Tool Schema Reference**: https://modelcontextprotocol.io/docs/concepts/tools

## Implementation Strategy

### Phase 1: Core Citation Network Tools
1. Add new API client methods to `courtlistener/client.go`
2. Define request/response types for citation network data
3. Implement MCP tool handlers in `main.go`
4. Add comprehensive error handling and validation

### Phase 2: Architecture Improvements
1. Add basic rate limiting to prevent API abuse
2. Implement response caching for frequently accessed data
3. Enhance error messages with actionable suggestions
4. Add structured logging for better debugging

### Technical Approach
- **Raw Data Focus**: Return structured JSON that AI can analyze flexibly
- **Consistent Patterns**: Follow existing tool implementation patterns
- **Proper Timeouts**: Use appropriate context timeouts (6s for lookups, 12s for metadata)
- **Error Handling**: Provide clear, actionable error messages

## Success Metrics
- Tools successfully return citation network data
- Data is structured for AI analysis without pre-processing
- Performance remains fast and reliable
- Error handling guides users to correct usage
- Documentation is clear and comprehensive

## CRITICAL DESIGN LESSON LEARNED

### The Human-Centric Tool Design Principle

**Problem**: Initially implemented citation network tools that required users to provide CourtListener opinion IDs or cluster IDs (e.g., `opinion_id: 8750210`). This replicated the same usability problem as the CourtListener website - forcing humans to adapt to database schema instead of tools adapting to human thinking.

**Root Cause**: Designed tools around internal API structure rather than user mental models. Legal professionals think in terms of:
- Citations: "Miranda v. Arizona, 384 U.S. 436"
- Case names: "Brown v. Board of Education"

They do NOT think in terms of:
- Opinion IDs: 8750210
- Cluster IDs: 4471972

**Solution**: Redesigned tools to accept human-readable input as the PRIMARY interface:
```json
{
  "citation": "Miranda v. Arizona, 384 U.S. 436",
  "case_name": "Brown v. Board of Education"
}
```

Advanced users can still provide IDs directly, but normal usage is citation/case-name based.

**Implementation**: Tools now automatically perform citation→ID lookup internally using existing search infrastructure.

**The Principle**:
> **NEVER force users to learn database IDs or internal schema.**
> **Tools must accept input in the format users naturally think about the domain.**
> **Hide complexity, expose simplicity.**

This principle applies to ALL future tool development. Always ask: "How do domain experts naturally refer to this concept?" Design the interface around that, not around the API structure.

## Future Expansion (Later Phases)
After proving citation network tools work well:
- `get_court_info` - Court directory and metadata (accept court names, not IDs)
- `get_judge_info` - Judge profiles and appointment history (accept judge names, not IDs)
- `get_docket_info` - Case proceedings and timeline data (accept citations/case names, not docket IDs)
- Enhanced caching and rate limiting features