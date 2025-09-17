package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"courtlistener-mcp/courtlistener"
	"courtlistener-mcp/mcp"
)

// Compiled regex patterns cached at package initialization for performance
var (
	// For case name processing
	caseNameCleanupRe = regexp.MustCompile(`(?i)\s*,?\s*et\s+al\.?`)
	caseNameNormalRe  = regexp.MustCompile(`\s+`)

	// For text analysis
	sentenceSplitRe = regexp.MustCompile(`[.!?]+`)
	quotedTextRe    = regexp.MustCompile(`"([^"]+)"`)
	longQuotedRe    = regexp.MustCompile(`'([^']{10,})'`) // At least 10 chars to avoid contractions

	// Citation patterns (cached for performance)
	citationPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\d+\s+U\.S\.\s+\d+`),           // US Reports
		regexp.MustCompile(`\d+\s+S\.\s*Ct\.\s+\d+`),        // Supreme Court Reporter
		regexp.MustCompile(`\d+\s+L\.\s*Ed\.\s*(?:2d\s+)?\d+`), // Lawyers' Edition
		regexp.MustCompile(`\d+\s+F\.\s*(?:2d|3d|4th|App)\.\s+\d+`), // Federal Reporters
		regexp.MustCompile(`\d+\s+F\.\s*Supp\.\s*(?:2d|3d)?\s+\d+`), // Federal Supplement
		regexp.MustCompile(`\d+\s+[A-Z][a-z]+\.\s+[A-Z][a-z]+\.\s+\d+`), // State reporters
	}

	// Case name patterns (cached for performance)
	caseNamePatterns = []*regexp.Regexp{
		// Standard "v." pattern with capital letters starting each party name
		regexp.MustCompile(`([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)\s+v\.\s+([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)`),
		// Without period after v
		regexp.MustCompile(`([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)\s+v\s+([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)`),
		// Handle "In re", "Ex parte", "Matter of" etc.
		regexp.MustCompile(`((?:In re|Ex parte|Matter of|Estate of)\s+[A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)`),
	}
)

type MCPServer struct {
	client      courtlistener.CourtListenerAPI
	initialized bool
}

func NewMCPServer(token string) *MCPServer {
	return &MCPServer{
		client: courtlistener.NewClient(token),
	}
}

// NewMCPServerWithClient creates an MCP server with a custom client implementation
// This enables dependency injection for testing and alternative implementations
func NewMCPServerWithClient(client courtlistener.CourtListenerAPI) *MCPServer {
	return &MCPServer{
		client: client,
	}
}

func (s *MCPServer) HandleRequest(req *mcp.JSONRPCRequest) *mcp.JSONRPCResponse {
	switch req.Method {
	case mcp.MethodInitialize:
		return s.handleInitialize(req)
	case mcp.MethodInitialized:
		s.initialized = true
		return nil // Notification, no response needed
	case mcp.MethodToolsList:
		return s.handleToolsList(req)
	case mcp.MethodToolsCall:
		return s.handleToolsCall(req)
	case mcp.MethodResourcesList:
		return s.handleResourcesList(req)
	case mcp.MethodResourcesRead:
		return s.handleResourcesRead(req)
	default:
		return &mcp.JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &mcp.JSONRPCError{
				Code:    mcp.ErrorCodeMethodNotFound,
				Message: fmt.Sprintf("Method not found: %s", req.Method),
			},
		}
	}
}

func (s *MCPServer) handleInitialize(req *mcp.JSONRPCRequest) *mcp.JSONRPCResponse {
	response := &mcp.InitializeResponse{
		ProtocolVersion: "2024-11-05",
		Capabilities: mcp.ServerCapabilities{
			Tools: &mcp.ToolsCapability{
				ListChanged: false,
			},
			Resources: &mcp.ResourcesCapability{
				Subscribe:   false,
				ListChanged: false,
			},
		},
		ServerInfo: mcp.ServerInfo{
			Name:    "courtlistener-mcp",
			Version: "1.0.0",
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  response,
	}
}

func (s *MCPServer) handleToolsList(req *mcp.JSONRPCRequest) *mcp.JSONRPCResponse {
	tools := []mcp.Tool{
		{
			Name:        "search_cases",
			Description: "Search for legal cases using CourtListener's database with various filters",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"query": {
						Type:        "string",
						Description: "Search query for case names, legal concepts, or keywords",
					},
					"case_name": {
						Type:        "string",
						Description: "Specific case name to search for",
					},
					"citation": {
						Type:        "string",
						Description: "Legal citation (e.g., '410 U.S. 113')",
					},
					"court": {
						Type:        "string",
						Description: "Court identifier (e.g., 'scotus', 'ca1', 'ca2')",
					},
					"judge": {
						Type:        "string",
						Description: "Judge name to filter by",
					},
					"date_filed_after": {
						Type:        "string",
						Description: "Find cases filed after this date (YYYY-MM-DD)",
						Pattern:     "^\\d{4}-\\d{2}-\\d{2}$",
					},
					"date_filed_before": {
						Type:        "string",
						Description: "Find cases filed before this date (YYYY-MM-DD)",
						Pattern:     "^\\d{4}-\\d{2}-\\d{2}$",
					},
					"precedential_status": {
						Type:        "string",
						Description: "Filter by precedential status",
						Enum:        []string{"Published", "Unpublished", "Errata", "Separate", "In-chambers", "Relating-to", "Unknown"},
					},
					"page": {
						Type:        "integer",
						Description: "Page number for pagination (starts at 1)",
						Minimum:     &[]int{1}[0],
					},
					"page_size": {
						Type:        "integer",
						Description: "Number of results per page (max 100, recommended: 20)",
						Minimum:     &[]int{1}[0],
						Maximum:     &[]int{100}[0],
					},
				},
			},
		},
		{
			Name:        "get_case_details",
			Description: "Get comprehensive details about a specific case including full metadata and citations",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"cluster_id": {
						Type:        "integer",
						Description: "CourtListener cluster ID for the case",
						Minimum:     &[]int{1}[0],
					},
				},
				Required: []string{"cluster_id"},
			},
		},
		{
			Name:        "list_opinions",
			Description: "List all opinion IDs within a case cluster to help find the right opinion to retrieve",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"cluster_id": {
						Type:        "integer",
						Description: "CourtListener cluster ID for the case",
						Minimum:     &[]int{1}[0],
					},
				},
				Required: []string{"cluster_id"},
			},
		},
		{
			Name:        "get_opinion_text",
			Description: "Retrieve the full text content of a legal opinion. Can accept either opinion_id or cluster_id. Returns plain text by default, or HTML if format='html'",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"opinion_id": {
						Type:        "integer",
						Description: "CourtListener opinion ID (preferred if you know it)",
						Minimum:     &[]int{1}[0],
					},
					"cluster_id": {
						Type:        "integer",
						Description: "CourtListener cluster ID (alternative if you don't know the opinion ID)",
						Minimum:     &[]int{1}[0],
					},
					"format": {
						Type:        "string",
						Description: "Output format: 'plain' (default) or 'html' to keep HTML formatting",
						Enum:        []string{"plain", "html"},
					},
				},
			},
		},
		{
			Name:        "get_complete_case",
			Description: "Get all opinions from a case. Returns plain text by default, or HTML if format='html'",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"cluster_id": {
						Type:        "integer",
						Description: "CourtListener cluster ID for the case",
						Minimum:     &[]int{1}[0],
					},
					"include_metadata": {
						Type:        "boolean", 
						Description: "Include case metadata and citation information (default: true)",
					},
					"format": {
						Type:        "string",
						Description: "Output format: 'plain' (default) or 'html' to keep HTML formatting",
						Enum:        []string{"plain", "html"},
					},
				},
				Required: []string{"cluster_id"},
			},
		},
		{
			Name:        "validate_citations",
			Description: "Validate and parse citations from text to prevent errors and ensure accurate legal references",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"text": {
						Type:        "string",
						Description: "Text containing citations to validate",
					},
				},
				Required: []string{"text"},
			},
		},
		{
			Name:        "hallucination_check",
			Description: "Verifies legal citations and returns case text with analysis instructions. When results are returned, analyze whether the author's assertion about the case is accurate based on the full opinion text provided.",
			InputSchema: mcp.ToolInputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"passage": {
						Type:        "string",
						Description: "The passage containing a legal citation and assertion to verify",
					},
				},
				Required: []string{"passage"},
			},
		},
	}

	response := &mcp.ToolsListResponse{
		Tools: tools,
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  response,
	}
}

func (s *MCPServer) handleToolsCall(req *mcp.JSONRPCRequest) *mcp.JSONRPCResponse {
	// Parse the tool call request
	var toolCall mcp.ToolCallRequest
	if req.Params != nil {
		paramBytes, err := json.Marshal(req.Params)
		if err != nil {
			return s.errorResponse(req.ID, mcp.ErrorCodeInvalidParams, "Invalid parameters")
		}
		if err := json.Unmarshal(paramBytes, &toolCall); err != nil {
			return s.errorResponse(req.ID, mcp.ErrorCodeInvalidParams, "Invalid tool call format")
		}
	}

	switch toolCall.Name {
	case "search_cases":
		return s.handleSearchCases(req.ID, toolCall.Arguments)
	case "get_case_details":
		return s.handleGetCaseDetails(req.ID, toolCall.Arguments)
	case "list_opinions":
		return s.handleListOpinions(req.ID, toolCall.Arguments)
	case "get_opinion_text":
		return s.handleGetOpinionText(req.ID, toolCall.Arguments)
	case "get_complete_case":
		return s.handleGetCompleteCase(req.ID, toolCall.Arguments)
	case "validate_citations":
		return s.handleValidateCitations(req.ID, toolCall.Arguments)
	case "hallucination_check":
		return s.handleHallucinationCheck(req.ID, toolCall.Arguments)
	default:
		return s.errorResponse(req.ID, mcp.ErrorCodeMethodNotFound, fmt.Sprintf("Unknown tool: %s", toolCall.Name))
	}
}

func (s *MCPServer) handleSearchCases(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
	params := courtlistener.SearchParams{}

	// Extract parameters
	if v, ok := args["query"].(string); ok {
		params.Query = v
	}
	if v, ok := args["case_name"].(string); ok {
		params.CaseName = v
	}
	citationProvided := false
	if v, ok := args["citation"].(string); ok {
		params.Citation = v
		citationProvided = true
	}
	if v, ok := args["court"].(string); ok {
		params.Court = v
	}
	if v, ok := args["judge"].(string); ok {
		params.Judge = v
	}
	if v, ok := args["date_filed_after"].(string); ok {
		params.DateFiledAfter = v
	}
	if v, ok := args["date_filed_before"].(string); ok {
		params.DateFiledBefore = v
	}
	if v, ok := args["precedential_status"].(string); ok {
		params.PrecedentialStatus = v
	}
	if v, ok := args["page"].(float64); ok {
		params.Page = int(v)
	}
	if v, ok := args["page_size"].(float64); ok {
		params.PageSize = int(v)
	}

	// Set default page size if not specified
	if params.PageSize == 0 {
		params.PageSize = 20
	}

	// Create context with 12-second timeout for search operations
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	var results *courtlistener.SearchResponse
	var err error

	// If only citation is provided (no other search criteria), use exact matching
	if citationProvided && params.Query == "" && params.CaseName == "" &&
	   params.Court == "" && params.Judge == "" {
		results, err = s.client.SearchCasesByExactCitation(ctx, params.Citation)
	} else {
		// Otherwise use regular search
		results, err = s.client.SearchCases(ctx, params)
	}

	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Search failed: %v", err))
	}

	// Format results as JSON
	resultJSON, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, "Failed to format results")
	}

	response := &mcp.ToolCallResponse{
		Content: []mcp.ToolContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Found %d cases matching your search criteria:\n\n%s", results.Count, string(resultJSON)),
			},
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  response,
	}
}
func (s *MCPServer) handleGetCaseDetails(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
	clusterIDFloat, ok := args["cluster_id"].(float64)
	if !ok {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "cluster_id must be an integer")
	}
	
	// Validate cluster_id range
	if clusterIDFloat < 1 || clusterIDFloat > 100000000 {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "cluster_id out of valid range")
	}
	
	clusterID := int(clusterIDFloat)

	// Create context with 12-second timeout for metadata operations
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	cluster, err := s.client.GetCluster(ctx, clusterID)
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Failed to get case details: %v", err))
	}

	// Format results as JSON
	resultJSON, err := json.MarshalIndent(cluster, "", "  ")
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, "Failed to format results")
	}

	response := &mcp.ToolCallResponse{
		Content: []mcp.ToolContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Case Details for Cluster ID %d:\n\n%s", clusterID, string(resultJSON)),
			},
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  response,
	}
}

func (s *MCPServer) handleGetOpinionText(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
	var opinion *courtlistener.Opinion
	var err error
	var opinionID int
	
	// Determine format (default to plain text)
	keepHTML := false
	if format, ok := args["format"].(string); ok && format == "html" {
		keepHTML = true
	}
	
	// Check if opinion_id is provided
	if opinionIDFloat, ok := args["opinion_id"].(float64); ok {
		// Validate opinion_id range
		if opinionIDFloat < 1 || opinionIDFloat > 100000000 {
			return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "opinion_id out of valid range")
		}
		opinionID = int(opinionIDFloat)
		// Create context with 40-second timeout for opinion text operations
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		opinion, err = s.client.GetOpinion(ctx, opinionID)
		if err != nil {
			return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Failed to get opinion ID %d: %v", opinionID, err))
		}
	} else if clusterIDFloat, ok := args["cluster_id"].(float64); ok {
		// If cluster_id is provided, get all opinions from the cluster
		clusterID := int(clusterIDFloat)
		// Create context with 40-second timeout for opinion text operations
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		text, err := s.client.GetAllOpinionsText(ctx, clusterID, keepHTML)
		if err != nil {
			return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Failed to get opinions for cluster ID %d: %v", clusterID, err))
		}
		
		response := &mcp.ToolCallResponse{
			Content: []mcp.ToolContent{
				{
					Type: "text",
					Text: text,
				},
			},
		}
		
		return &mcp.JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result:  response,
		}
	} else {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "Either opinion_id or cluster_id must be provided")
	}

	// Get text from the single opinion
	text := opinion.GetText(keepHTML)
	if text == "" {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("No text content available for opinion ID %d", opinionID))
	}
	
	// Create output with opinion metadata
	var textContent strings.Builder
	textContent.WriteString(fmt.Sprintf("Opinion ID: %d\n", opinion.ID))
	if opinion.Type != "" {
		textContent.WriteString(fmt.Sprintf("Type: %s\n", opinion.Type))
	}
	if opinion.PerCuriam {
		textContent.WriteString("Per Curiam: Yes\n")
	}
	textContent.WriteString(strings.Repeat("=", 50) + "\n")
	textContent.WriteString("OPINION TEXT:\n")
	textContent.WriteString(strings.Repeat("=", 50) + "\n\n")
	textContent.WriteString(text)

	response := &mcp.ToolCallResponse{
		Content: []mcp.ToolContent{
			{
				Type: "text",
				Text: textContent.String(),
			},
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  response,
	}
}

func (s *MCPServer) handleListOpinions(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
	clusterIDFloat, ok := args["cluster_id"].(float64)
	if !ok {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "cluster_id must be an integer")
	}
	clusterID := int(clusterIDFloat)

	// Create context with 12-second timeout for metadata operations
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	opinionIDs, err := s.client.GetOpinionsInCluster(ctx, clusterID)
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Failed to get opinions for cluster %d: %v", clusterID, err))
	}

	var resultText strings.Builder
	resultText.WriteString(fmt.Sprintf("Opinion IDs in Cluster %d:\n\n", clusterID))
	
	if len(opinionIDs) == 0 {
		resultText.WriteString("No opinions found in this cluster.")
	} else {
		resultText.WriteString(fmt.Sprintf("Found %d opinion(s):\n", len(opinionIDs)))
		for i, opinionID := range opinionIDs {
			resultText.WriteString(fmt.Sprintf("%d. Opinion ID: %d\n", i+1, opinionID))
		}
		resultText.WriteString("\nYou can use these opinion IDs with the get_opinion_text tool to retrieve the full text of specific opinions.")
	}

	response := &mcp.ToolCallResponse{
		Content: []mcp.ToolContent{
			{
				Type: "text",
				Text: resultText.String(),
			},
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  response,
	}
}

func (s *MCPServer) handleGetCompleteCase(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
	clusterIDFloat, ok := args["cluster_id"].(float64)
	if !ok {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "cluster_id must be an integer")
	}
	clusterID := int(clusterIDFloat)
	
	// Determine format (default to plain text)
	keepHTML := false
	if format, ok := args["format"].(string); ok && format == "html" {
		keepHTML = true
	}
	
	includeMetadata := true
	if v, ok := args["include_metadata"].(bool); ok {
		includeMetadata = v
	}

	var fullText strings.Builder
	
	// Get case metadata if requested
	if includeMetadata {
		// Create context with 12-second timeout for metadata operations
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		cluster, err := s.client.GetCluster(ctx, clusterID)
		if err != nil {
			return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Failed to get case metadata: %v", err))
		}
		
		fullText.WriteString(strings.Repeat("=", 60) + "\n")
		fullText.WriteString("CASE INFORMATION\n")
		fullText.WriteString(strings.Repeat("=", 60) + "\n")
		fullText.WriteString(fmt.Sprintf("Case Name: %s\n", cluster.CaseName))
		fullText.WriteString(fmt.Sprintf("Court: %d\n", cluster.Court))
		fullText.WriteString(fmt.Sprintf("Date Filed: %s\n", cluster.DateFiled))
		
		// Add citations if available
		if cluster.FederalCiteOne != "" {
			fullText.WriteString(fmt.Sprintf("Citation: %s", cluster.FederalCiteOne))
			if cluster.FederalCiteTwo != "" {
				fullText.WriteString(fmt.Sprintf(", %s", cluster.FederalCiteTwo))
			}
			if cluster.FederalCiteThree != "" {
				fullText.WriteString(fmt.Sprintf(", %s", cluster.FederalCiteThree))
			}
			fullText.WriteString("\n")
		}
		
		if cluster.Syllabus != "" {
			fullText.WriteString(fmt.Sprintf("\nSyllabus: %s\n", cluster.Syllabus))
		}
		
		fullText.WriteString("\n" + strings.Repeat("=", 60) + "\n")
		fullText.WriteString("OPINION TEXT\n")
		fullText.WriteString(strings.Repeat("=", 60) + "\n\n")
	}

	// Get all opinions text
	// Create context with 40-second timeout for opinion text operations
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	opinionsText, err := s.client.GetAllOpinionsText(ctx, clusterID, keepHTML)
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Failed to get opinions: %v", err))
	}
	
	fullText.WriteString(opinionsText)

	response := &mcp.ToolCallResponse{
		Content: []mcp.ToolContent{
			{
				Type: "text",
				Text: fullText.String(),
			},
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  response,
	}
}

func (s *MCPServer) handleValidateCitations(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
	text, ok := args["text"].(string)
	if !ok {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "text must be a string")
	}

	// Create context with 6-second timeout for quick validation operations
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	citations, err := s.client.ValidateCitation(ctx, text)
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Citation validation failed: %v", err))
	}

	var resultText string
	if len(citations) == 0 {
		resultText = "No valid citations found in the provided text."
	} else {
		resultText = fmt.Sprintf("Found %d potential citation(s):\n\n", len(citations))
		for i, citation := range citations {
			resultText += fmt.Sprintf("%d. %s\n", i+1, citation)
		}
		resultText += "\nNote: These are potential citations found by pattern matching. Verify accuracy manually."
	}

	response := &mcp.ToolCallResponse{
		Content: []mcp.ToolContent{
			{
				Type: "text",
				Text: resultText,
			},
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  response,
	}
}

// New handler for hallucination_check tool
func (s *MCPServer) handleHallucinationCheck(id interface{}, args map[string]interface{}) *mcp.JSONRPCResponse {
	passage, ok := args["passage"].(string)
	if !ok {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, "passage must be a string")
	}
	
	// Validate passage length to prevent memory exhaustion (500KB limit, ~160 pages)
	const MaxPassageLength = 500000 // 500KB
	if len(passage) > MaxPassageLength {
		return s.errorResponse(id, mcp.ErrorCodeInvalidParams, 
			fmt.Sprintf("passage exceeds maximum length of %d characters", MaxPassageLength))
	}
	
	// Extract citation from the passage
	citation := extractCitation(passage)
	if citation == "" {
		// Build a response indicating no citation found
		response := map[string]interface{}{
			"status": "no_citation_found",
			"original_passage": passage,
			"error": "No legal citation found in the provided passage",
			"analysis_instructions": map[string]interface{}{
				"task": "No legal citation was detected in the passage",
				"note": "A valid legal citation typically follows patterns like '123 F.2d 456' or '456 U.S. 789'",
			},
		}
		
		return &mcp.JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: &mcp.ToolCallResponse{
				Content: []mcp.ToolContent{{
					Type: "text",
					Text: formatAsJSON(response),
				}},
			},
		}
	}
	
	// Use the new exact citation search method
	// Create context with 12-second timeout for search operations
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	results, err := s.client.SearchCasesByExactCitation(ctx, citation)
	
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Search failed: %v", err))
	}
	
	if results.Count == 0 {
		// Build a response indicating citation not found
		response := map[string]interface{}{
			"status": "citation_not_found",
			"citation_searched": citation,
			"original_passage": passage,
			"error": fmt.Sprintf("No cases found with exact citation '%s' in CourtListener database", citation),
			"analysis_instructions": map[string]interface{}{
				"task": "The citation could not be verified",
				"note": "The citation may be incorrect or not available in the database",
			},
		}
		
		return &mcp.JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: &mcp.ToolCallResponse{
				Content: []mcp.ToolContent{{
					Type: "text",
					Text: formatAsJSON(response),
				}},
			},
		}
	}
	
	// Handle multiple exact matches (rare but possible)
	if results.Count > 1 {
		// Try to match based on case name in passage
		var bestMatch *courtlistener.SearchResult
		passageLower := strings.ToLower(passage)
		
		for i := range results.Results {
			result := &results.Results[i]
			caseNameLower := strings.ToLower(result.CaseName)
			
			// Check if this case name appears in the passage
			if strings.Contains(passageLower, caseNameLower) || 
			   strings.Contains(passageLower, simplifyName(caseNameLower)) {
				bestMatch = result
				break
			}
			
			// Also check for partial matches
			parts := strings.Split(caseNameLower, " v. ")
			for _, part := range parts {
				if len(part) > 3 && strings.Contains(passageLower, strings.ToLower(part)) {
					if bestMatch == nil {
						bestMatch = result
					}
				}
			}
		}
		
		// If we found a match based on name, use it
		if bestMatch != nil {
			results.Results = []courtlistener.SearchResult{*bestMatch}
			results.Count = 1
		}
		// Otherwise, we'll note the ambiguity in the response
	}
	
	// Get the full opinion text for the first (or only) result
	clusterID := results.Results[0].ClusterID
	// Create context with 40-second timeout for opinion text operations
	opinionCtx, opinionCancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer opinionCancel()
	opinionsText, err := s.client.GetAllOpinionsText(opinionCtx, clusterID, false) // Get plain text
	
	if err != nil {
		return s.errorResponse(id, mcp.ErrorCodeInternalError, fmt.Sprintf("Failed to retrieve opinion text: %v", err))
	}
	
	// Extract case name from passage and compare
	passageCaseName := extractCaseNameFromPassage(passage)
	actualCaseName := results.Results[0].CaseName
	
	// Determine the level of case name match
	var caseNameFlag string
	var caseNameNote string
	
	if passageCaseName != "" {
		passageLower := strings.ToLower(passageCaseName)
		actualLower := strings.ToLower(actualCaseName)
		
		// Check for exact match (case-insensitive)
		if passageLower == actualLower {
			caseNameFlag = "green"
			caseNameNote = "Case names match exactly"
		} else {
			// Check for minor variations (yellow flag conditions)
			// 1. One contains the other (abbreviations, et al., etc.)
			if strings.Contains(passageLower, actualLower) || strings.Contains(actualLower, passageLower) {
				caseNameFlag = "yellow"
				caseNameNote = fmt.Sprintf("Minor discrepancy: passage has '%s' but database shows '%s'", passageCaseName, actualCaseName)
			} else {
				// 2. Check for plural/singular differences (Daniel vs Daniels)
				passageClean := strings.ReplaceAll(passageLower, ".", "")
				actualClean := strings.ReplaceAll(actualLower, ".", "")
				
				if strings.TrimSuffix(passageClean, "s") == actualClean || 
				   passageClean == strings.TrimSuffix(actualClean, "s") {
					caseNameFlag = "yellow"
					caseNameNote = fmt.Sprintf("Minor discrepancy: passage has '%s' but database shows '%s'", passageCaseName, actualCaseName)
				} else {
					// 3. Check if they share significant words (party names)
					passageWords := strings.Fields(passageLower)
					actualWords := strings.Fields(actualLower)
					commonWords := 0
					significantWords := 0
					
					// Count significant shared words (not "v", "the", "of", etc.)
					skipWords := map[string]bool{"v": true, "v.": true, "vs": true, "vs.": true, 
					                            "the": true, "of": true, "and": true, "&": true,
					                            "in": true, "re": true, "ex": true, "parte": true}
					
					for _, pw := range passageWords {
						if !skipWords[pw] && len(pw) > 2 {
							significantWords++
							for _, aw := range actualWords {
								if pw == aw || strings.TrimSuffix(pw, "s") == aw || pw == strings.TrimSuffix(aw, "s") {
									commonWords++
									break
								}
							}
						}
					}
					
					// Decision logic for yellow vs red flag
					if commonWords >= 2 || (commonWords == 1 && significantWords <= 2) {
						// Yellow flag: Some commonality exists
						caseNameFlag = "yellow"
						caseNameNote = fmt.Sprintf("Discrepancy: passage has '%s' but database shows '%s'", passageCaseName, actualCaseName)
					} else {
						// Red flag: Names appear completely different
						caseNameFlag = "red"
						caseNameNote = fmt.Sprintf("SIGNIFICANT DISCREPANCY: passage references '%s' but citation belongs to '%s'. Verify this is the correct case.", passageCaseName, actualCaseName)
					}
				}
			}
		}
	} else {
		// Couldn't extract a case name from passage
		caseNameFlag = "none"
		caseNameNote = "Could not extract case name from passage"
	}
	
	// Extract the assertion from the passage
	assertion := extractAssertion(passage, results.Results[0].CaseName, citation)
	
	// Extract any quoted text from the passage
	quotedText := extractQuotedText(passage)
	
	// Build the response
	responseData := map[string]interface{}{
		"status": "success",
		"citation_verified": true,
		"case_found": map[string]interface{}{
			"name": results.Results[0].CaseName,
			"citation": citation,
			"court": results.Results[0].Court,
			"cluster_id": clusterID,
		},
		"case_names": map[string]interface{}{
			"as_written": passageCaseName,
			"in_database": actualCaseName,
			"match_flag": caseNameFlag,  // "green", "yellow", "red", or "none"
			"match_note": caseNameNote,
		},
		"original_passage": passage,
		"extracted_assertion": assertion,
		"quoted_text_in_passage": quotedText,
		"opinion_text": opinionsText,
		"analysis_instructions": map[string]interface{}{
			"task": "Analyze whether the author's assertion about this case is accurate",
			"steps": []string{
				"1. Verify the case name (check 'match_flag' in case_names - yellow=minor discrepancy, red=major discrepancy)",
				"2. Identify what specific aspect of the case the author is citing (holding, facts, procedure, dissent, etc.)",
				"3. Search the opinion text for relevant passages related to the assertion",
				"4. Determine if the assertion is supported, contradicted, partially correct, or mischaracterized",
				"5. Note the source within the opinion (majority, dissent, concurrence, footnote, dicta)",
				"6. Check if any quoted language actually appears in the opinion",
				"7. Consider whether the assertion takes the case out of context",
			},
			"important_note": "Legal citations can reference many aspects of a case: holdings, facts, procedure, dissents, concurrences, footnotes, or dicta. The citation may be accurate even if it doesn't reference the main holding. Determine what specific aspect is being cited and evaluate accuracy accordingly.",
			"quoted_text_to_verify": quotedText,
		},
		"analysis_guidance": "After reviewing the opinion text, provide a clear assessment of whether the author's use of this citation is accurate, misleading, or incorrect. Be specific about what aspect of the case is being referenced.",
	}
	
	// Add note if multiple cases were found
	if results.Count > 1 {
		allMatches := make([]string, 0)
		for _, r := range results.Results {
			allMatches = append(allMatches, r.CaseName)
		}
		responseData["warning"] = fmt.Sprintf("Multiple cases (%d) found with this exact citation. Using the first/best match.", results.Count)
		responseData["all_matches"] = allMatches
	}
	
	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: &mcp.ToolCallResponse{
			Content: []mcp.ToolContent{{
				Type: "text",
				Text: formatAsJSON(responseData),
			}},
		},
	}
}

// Helper function to extract legal citations from text
func extractCitation(passage string) string {
	// Enhanced regex to match various citation formats
	// Handles: "123 F.2d 456", "456 U.S. 789", "227 N.W.2d 169", etc.
	
	for _, re := range citationPatterns {
		if match := re.FindString(passage); match != "" {
			return strings.TrimSpace(match)
		}
	}
	
	return ""
}

// extractCaseNameFromPassage attempts to extract the case name from a passage
// Returns empty string if no case name pattern is found
func extractCaseNameFromPassage(passage string) string {
	// Look for common case name patterns like "Party v. Party" or "Party v Party"
	// This regex is intentionally simple to avoid over-matching
	
	for _, re := range caseNamePatterns {
		if matches := re.FindStringSubmatch(passage); len(matches) > 0 {
			return matches[0]
		}
	}
	
	return ""
}

// Helper function to extract the assertion about the case
func extractAssertion(passage, caseName, citation string) string {
	// Try to extract the sentence or clause that contains the case reference
	// This is a simple implementation - could be made more sophisticated
	
	// Split by sentence-ending punctuation
	sentences := sentenceSplitRe.Split(passage, -1)
	
	for _, sentence := range sentences {
		// Check if this sentence contains the case name or citation
		if strings.Contains(sentence, caseName) || strings.Contains(sentence, citation) ||
		   strings.Contains(sentence, simplifyName(caseName)) {
			// This sentence likely contains the assertion
			return strings.TrimSpace(sentence)
		}
	}
	
	// If we can't find a specific sentence, return the whole passage
	return passage
}

// Helper function to extract quoted text from the passage
func extractQuotedText(passage string) []string {
	var quotes []string
	
	// Look for text in double quotes
	matches := quotedTextRe.FindAllStringSubmatch(passage, -1)
	for _, match := range matches {
		if len(match) > 1 {
			quotes = append(quotes, match[1])
		}
	}
	
	// Also look for text in single quotes (if it seems like a quote, not just an apostrophe)
	matches2 := longQuotedRe.FindAllStringSubmatch(passage, -1)
	for _, match := range matches2 {
		if len(match) > 1 {
			quotes = append(quotes, match[1])
		}
	}
	
	return quotes
}

// Helper function to simplify case names for comparison
func simplifyName(name string) string {
	// Remove common abbreviations and punctuation for comparison
	simplified := strings.ReplaceAll(name, "Inc.", "")
	simplified = strings.ReplaceAll(simplified, "Corp.", "")
	simplified = strings.ReplaceAll(simplified, "Co.", "")
	simplified = strings.ReplaceAll(simplified, "Ltd.", "")
	simplified = strings.ReplaceAll(simplified, ",", "")
	simplified = strings.ReplaceAll(simplified, ".", "")
	simplified = strings.ReplaceAll(simplified, "&", "")
	simplified = strings.TrimSpace(simplified)
	return simplified
}

// Helper function to format response as JSON
func formatAsJSON(data interface{}) string {
	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Sprintf("Error formatting response: %v", err)
	}
	return string(jsonBytes)
}

func (s *MCPServer) handleResourcesList(req *mcp.JSONRPCRequest) *mcp.JSONRPCResponse {
	resources := []mcp.Resource{
		{
			URI:         "courtlistener://api-docs",
			Name:        "CourtListener API Documentation",
			Description: "Information about CourtListener's REST API v4",
			MimeType:    "text/plain",
		},
		{
			URI:         "courtlistener://status",
			Name:        "Server Status",
			Description: "Current status of the CourtListener MCP server",
			MimeType:    "text/plain",
		},
	}

	response := &mcp.ResourcesListResponse{
		Resources: resources,
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  response,
	}
}

func (s *MCPServer) handleResourcesRead(req *mcp.JSONRPCRequest) *mcp.JSONRPCResponse {
	var readReq mcp.ResourceReadRequest
	if req.Params != nil {
		paramBytes, err := json.Marshal(req.Params)
		if err != nil {
			return s.errorResponse(req.ID, mcp.ErrorCodeInvalidParams, "Invalid parameters")
		}
		if err := json.Unmarshal(paramBytes, &readReq); err != nil {
			return s.errorResponse(req.ID, mcp.ErrorCodeInvalidParams, "Invalid resource read format")
		}
	}

	var content string
	switch readReq.URI {
	case "courtlistener://api-docs":
		content = `CourtListener API v4 Documentation

Base URL: https://www.courtlistener.com/api/rest/v4/

Key Endpoints:
- /search/ - Search for cases, dockets, and opinions
- /clusters/{id}/ - Get case cluster details
- /opinions/{id}/ - Get opinion text and metadata

Authentication: 
- Use Token authentication in Authorization header
- Format: "Authorization: Token YOUR_TOKEN"

Search Types:
- o: Case law (opinions) - default
- r: RECAP documents  
- d: Dockets
- p: People (judges, attorneys)
- oa: Oral arguments

This MCP server provides tools to interact with CourtListener's database
of legal cases, opinions, and court documents.`

	case "courtlistener://status":
		content = fmt.Sprintf(`CourtListener MCP Server Status

Server: courtlistener-mcp v1.0.0
Protocol: MCP 2024-11-05
Initialized: %t

Available Tools:
- search_cases: Search legal cases
- get_case_details: Get case metadata  
- get_opinion_text: Retrieve full opinion text
- get_complete_case: Get all opinions from a case
- list_opinions: List opinion IDs in a cluster
- validate_citations: Parse and validate citations
- hallucination_check: Verify legal citation accuracy

API Status: Connected to CourtListener v4 API
Base URL: %s`, s.initialized, courtlistener.BaseURL)

	default:
		return s.errorResponse(req.ID, mcp.ErrorCodeInvalidParams, fmt.Sprintf("Unknown resource: %s", readReq.URI))
	}

	response := &mcp.ResourceReadResponse{
		Contents: []mcp.ResourceContent{
			{
				URI:      readReq.URI,
				MimeType: "text/plain",
				Text:     content,
			},
		},
	}

	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  response,
	}
}

func (s *MCPServer) errorResponse(id interface{}, code int, message string) *mcp.JSONRPCResponse {
	return &mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &mcp.JSONRPCError{
			Code:    code,
			Message: message,
		},
	}
}

func main() {
	// Get API token from environment variable
	token := os.Getenv("COURTLISTENER_TOKEN")
	if token == "" {
		log.Fatal("COURTLISTENER_TOKEN environment variable is required")
	}

	// Create MCP server
	server := NewMCPServer(token)

	// Set up signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start signal handling goroutine
	go func() {
		sig := <-sigChan
		log.Printf("Received signal: %v, initiating graceful shutdown...", sig)
		cancel()
	}()

	// Handle stdio communication
	scanner := bufio.NewScanner(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	log.Println("CourtListener MCP Server started")

	// Main processing loop with context cancellation support
	for {
		select {
		case <-ctx.Done():
			log.Println("Shutdown signal received, exiting...")
			return
		default:
			// Check if there's input available
			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					log.Printf("Error reading from stdin: %v", err)
				}
				return
			}

			line := scanner.Text()
			if line == "" {
				continue
			}

			// Parse JSON-RPC request
			var req mcp.JSONRPCRequest
			if err := json.Unmarshal([]byte(line), &req); err != nil {
				// Send parse error
				errorResp := &mcp.JSONRPCResponse{
					JSONRPC: "2.0",
					ID:      nil,
					Error: &mcp.JSONRPCError{
						Code:    mcp.ErrorCodeParseError,
						Message: "Parse error",
					},
				}
				encoder.Encode(errorResp)
				continue
			}

			// Handle request
			response := server.HandleRequest(&req)
			if response != nil {
				encoder.Encode(response)
			}
		}
	}
}
