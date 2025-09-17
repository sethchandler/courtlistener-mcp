# Citation Network Implementation Summary

## Overview
This document outlines the complete refactoring of the CourtListener MCP citation network tools based on user requirements for better usability, pagination handling, and simplified output.

## What Was Implemented

### 1. Human-Centric Tool Design ✅
**Problem Solved**: Original tools required users to provide CourtListener opinion IDs or cluster IDs (e.g., `opinion_id: 8750210`), forcing humans to adapt to database schema instead of natural legal thinking.

**Solution**: Redesigned tools to accept human-readable input as the PRIMARY interface:
```json
{
  "citation": "Miranda v. Arizona, 384 U.S. 436",
  "case_name": "Brown v. Board of Education"
}
```

**Implementation**: Tools now automatically perform citation→ID lookup internally using existing search infrastructure.

### 2. Pagination Handling ✅
**Problem Solved**: CourtListener only serves 20 citations at a time with "next" links, requiring pagination to get complete citation networks.

**Solution**: Created `FetchAllCitations()` method in `courtlistener/client.go` that automatically follows "next" links until null.

**Implementation Details**:
```go
func (c *Client) FetchAllCitations(ctx context.Context, direction string, opinionID int) ([]OpinionCitation, error) {
    var allResults []OpinionCitation

    // Build initial query based on direction
    var queryParams map[string]string
    if direction == "forward" {
        queryParams = map[string]string{
            "citing_opinion": fmt.Sprintf("%d", opinionID),
            "page_size":      "100",
        }
    } else { // reverse
        queryParams = map[string]string{
            "cited_opinion": fmt.Sprintf("%d", opinionID),
            "page_size":     "100",
        }
    }

    // Pagination loop following "next" links until null
    for {
        // ... HTTP request and response handling
        allResults = append(allResults, result.Results...)

        if result.Next == "" {
            break // No more pages
        }
        url = result.Next
    }

    return allResults, nil
}
```

### 3. Simplified Output Format ✅
**Problem Solved**: Tools returned raw API data that was hard to use.

**Solution**: Clean, structured output with just `id` and `depth` fields by default:
```json
{
  "citing_case": "Miranda v. Arizona, 384 U.S. 436",
  "results": [
    {"id": 12345, "depth": 1},
    {"id": 67890, "depth": 2}
  ]
}
```

### 4. Unified Architecture ✅
**Problem Solved**: Both tools used nearly identical API calls with code duplication.

**Solution**: Created single `handleCitationNetworkUnified()` function that handles both directions:
```go
func (s *MCPServer) handleCitationNetworkUnified(id interface{}, args map[string]interface{}, direction string) *mcp.JSONRPCResponse {
    // ... unified logic for both forward and reverse citations
}

func (s *MCPServer) handleGetCitationNetwork(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
    return s.handleCitationNetworkUnified(id, args, "forward")
}

func (s *MCPServer) handleGetOpinionsCited(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
    return s.handleCitationNetworkUnified(id, args, "reverse")
}
```

### 5. Direct URL Parsing ✅
**Problem Solved**: Unnecessary API calls to convert between opinion IDs and cluster IDs.

**Solution**: Extract opinion IDs directly from URLs using string parsing:
```go
// Extract opinion ID directly from URL (format: .../opinions/ID/)
if strings.Contains(urlToExtract, "/opinions/") {
    parts := strings.Split(urlToExtract, "/")
    for i, part := range parts {
        if part == "opinions" && i+1 < len(parts) {
            if opinionIDStr := parts[i+1]; opinionIDStr != "" {
                if extractedID, err := strconv.Atoi(opinionIDStr); err == nil {
                    citationID = extractedID
                }
            }
            break
        }
    }
}
```

## Files Modified

### Core Implementation Files
- **`courtlistener/client.go`**: Added `FetchAllCitations()` method for pagination handling
- **`main.go`**:
  - Added `handleCitationNetworkUnified()` function
  - Simplified both citation network tool handlers
  - Updated tool descriptions to reflect human-centric design

### Test Files Created
- **`test_citation_network.json`**: Test forward citations with Miranda citation
- **`test_opinions_cited.json`**: Test reverse citations with Brown v. Board

## Design Principle Established

### The Human-Centric Tool Design Principle
> **NEVER force users to learn database IDs or internal schema.**
> **Tools must accept input in the format users naturally think about the domain.**
> **Hide complexity, expose simplicity.**

This principle now applies to ALL tool development. Always ask: "How do domain experts naturally refer to this concept?" Design the interface around that, not around the API structure.

## API Interface

### Both Tools Now Support
1. **Primary Usage** (human-friendly):
   ```json
   {"citation": "Miranda v. Arizona, 384 U.S. 436"}
   {"case_name": "Brown v. Board of Education"}
   ```

2. **Advanced Usage** (for power users):
   ```json
   {"opinion_id": 8750210}
   {"cluster_id": 4471972}
   ```

### Output Format
```json
{
  "citing_case": "Miranda v. Arizona, 384 U.S. 436",
  "results": [
    {"id": 8750211, "depth": 1},
    {"id": 8750212, "depth": 2},
    {"id": 8750213, "depth": 1}
  ]
}
```

## Performance Improvements

1. **Complete Data**: No more 20-result limitation - gets full citation networks
2. **Fewer API Calls**: Direct URL parsing eliminates conversion calls
3. **Better Timeouts**: 15-second timeout accounts for pagination time
4. **Optimized Queries**: Uses page_size=100 for fewer requests

## Backward Compatibility

- All existing functionality preserved
- Advanced users can still provide opinion_id or cluster_id directly
- New human-friendly interface is primary, but doesn't break existing usage

## Success Metrics Achieved

✅ Tools successfully return complete citation network data
✅ Data is structured for AI analysis without pre-processing
✅ Performance remains fast and reliable
✅ Error handling guides users to correct usage
✅ Human-centric design eliminates ID lookup burden
✅ Pagination automatically handled
✅ Output format is clean and consistent

## Testing

Created test files for both tools:
- Forward citations: `test_citation_network.json`
- Reverse citations: `test_opinions_cited.json`

## Next Steps

This implementation serves as the foundation for future tool development. The human-centric design principle and pagination handling patterns should be applied to:

- `get_court_info` - Accept court names, not IDs
- `get_judge_info` - Accept judge names, not IDs
- `get_docket_info` - Accept citations/case names, not docket IDs

## Architecture Decision

The unified approach eliminates code duplication while maintaining clear separation of concerns. The pagination handling is abstracted into the client layer, keeping the main handlers focused on business logic and response formatting.