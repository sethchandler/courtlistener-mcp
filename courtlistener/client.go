package courtlistener

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"courtlistener-mcp/internal/textutils"
)

const (
	BaseURL = "https://www.courtlistener.com/api/rest/v4"
)

// CourtListenerAPI defines the interface for CourtListener operations
// This interface facilitates testing and future expansion of functionality
type CourtListenerAPI interface {
	// Search operations
	SearchCases(ctx context.Context, params SearchParams) (*SearchResponse, error)
	SearchCasesByExactCitation(ctx context.Context, citation string) (*SearchResponse, error)

	// Case and opinion retrieval
	GetCluster(ctx context.Context, clusterID int) (*Cluster, error)
	GetOpinion(ctx context.Context, opinionID int) (*Opinion, error)
	GetOpinionsInCluster(ctx context.Context, clusterID int) ([]int, error)
	GetAllOpinionsText(ctx context.Context, clusterID int, keepHTML bool) (string, error)

	// Validation
	ValidateCitation(ctx context.Context, text string) ([]string, error)

	// Citation Lookup
	LookupCitation(ctx context.Context, req CitationLookupRequest) (*CitationLookupResponse, error)

	// Citation Network Analysis
	GetCitationNetwork(ctx context.Context, opinionID int) (*OpinionCitationsResponse, error)
	GetOpinionsCited(ctx context.Context, opinionID int) (*OpinionCitationsResponse, error)
	FetchAllCitations(ctx context.Context, direction string, opinionID int) ([]OpinionCitation, error)
}

// Client represents a CourtListener API client
type Client struct {
	HTTPClient *http.Client
	Token      string
	BaseURL    string
}

// NewClient creates a new CourtListener API client
func NewClient(token string) *Client {
	// Configure HTTP transport with connection pooling and optimized settings
	transport := &http.Transport{
		MaxIdleConns:        50,               // Increased pool size for better reuse
		MaxConnsPerHost:     10,               // Limit concurrent connections per host
		MaxIdleConnsPerHost: 10,               // Keep connections alive per host
		IdleConnTimeout:     90 * time.Second, // Keep idle connections for 90s
		TLSHandshakeTimeout: 10 * time.Second, // TLS handshake timeout

		// Connection and response timeouts
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,

		// Enable HTTP/2 for better performance
		ForceAttemptHTTP2: true,
	}

	return &Client{
		HTTPClient: &http.Client{
			Transport: transport,
			Timeout:   45 * time.Second, // Increased from 30s to accommodate longer operations
		},
		Token:   token,
		BaseURL: BaseURL,
	}
}

// Search Parameters
type SearchParams struct {
	Query              string `json:"q,omitempty"`
	Type               string `json:"type,omitempty"`
	CaseName           string `json:"case_name,omitempty"`
	Citation           string `json:"citation,omitempty"`
	Court              string `json:"court,omitempty"`
	Judge              string `json:"judge,omitempty"`
	DateFiledAfter     string `json:"date_filed_after,omitempty"`
	DateFiledBefore    string `json:"date_filed_before,omitempty"`
	PrecedentialStatus string `json:"precedential_status,omitempty"`
	Page               int    `json:"page,omitempty"`
	PageSize           int    `json:"page_size,omitempty"`
}

// Response Types
type SearchResponse struct {
	Count    int           `json:"count"`
	Next     string        `json:"next"`
	Previous string        `json:"previous"`
	Results  []SearchResult `json:"results"`
}

type SearchResult struct {
	ID          int      `json:"id"`
	Court       string   `json:"court"`
	AbsoluteURL string   `json:"absolute_url"`
	Syllabus    string   `json:"syllabus"`
	CaseName    string   `json:"case_name,omitempty"`
	Citation    []string `json:"citation,omitempty"`
	ClusterID   int      `json:"cluster_id,omitempty"`
}

type Cluster struct {
	ID                 int             `json:"id"`
	AbsoluteURL        string          `json:"absolute_url"`
	Panel              []interface{}   `json:"panel"`
	NonParticipating   []interface{}   `json:"non_participating_judges"`
	DateCreated        string          `json:"date_created"`
	DateModified       string          `json:"date_modified"`
	DateFiled          string          `json:"date_filed"`
	DateFiledIsCertain bool            `json:"date_filed_is_certain"`
	Slug               string          `json:"slug"`
	CaseName           string          `json:"case_name"`
	CaseNameShort      string          `json:"case_name_short"`
	CaseNameFull       string          `json:"case_name_full"`
	FederalCiteOne     string          `json:"federal_cite_one"`
	FederalCiteTwo     string          `json:"federal_cite_two"`
	FederalCiteThree   string          `json:"federal_cite_three"`
	StateCiteOne       string          `json:"state_cite_one"`
	StateCiteTwo       string          `json:"state_cite_two"`
	StateCiteThree     string          `json:"state_cite_three"`
	StateCiteRegional  string          `json:"state_cite_regional"`
	SpecialtyCiteOne   string          `json:"specialty_cite_one"`
	Scotus             bool            `json:"scotus_early_cite"`
	LexisCite          string          `json:"lexis_cite"`
	WestlawCite        string          `json:"westlaw_cite"`
	NeutralCite        string          `json:"neutral_cite"`
	Scdb               interface{}     `json:"scdb"`
	Source             string          `json:"source"`
	Procedural         string          `json:"procedural_history"`
	Attorneys          string          `json:"attorneys"`
	Nature             string          `json:"nature_of_suit"`
	Posture            string          `json:"posture"`
	Syllabus           string          `json:"syllabus"`
	Headnotes          string          `json:"headnotes"`
	Summary            string          `json:"summary"`
	Disposition        string          `json:"disposition"`
	History            string          `json:"history"`
	OtherDates         string          `json:"other_dates"`
	CrossReference     string          `json:"cross_reference"`
	Correction         string          `json:"correction"`
	CitationCount      int             `json:"citation_count"`
	PrecedentialStatus string          `json:"precedential_status"`
	DateBlocked        string          `json:"date_blocked"`
	Blocked            bool            `json:"blocked"`
	Court              int             `json:"court"`
	SubOpinions        []string        `json:"sub_opinions"`
	PanelIDs           []string        `json:"panel_ids"`
	NonParticipatingIDs []string       `json:"non_participating_judge_ids"`
}

type Opinion struct {
	ID               int         `json:"id"`
	AbsoluteURL      string      `json:"absolute_url"`
	Cluster          string      `json:"cluster"`
	DateCreated      string      `json:"date_created"`
	DateModified     string      `json:"date_modified"`
	Author           interface{} `json:"author"`
	PerCuriam        bool        `json:"per_curiam"`
	JoinedBy         []interface{} `json:"joined_by"`
	Type             string      `json:"type"`
	Sha1             string      `json:"sha1"`
	PageCount        int         `json:"page_count"`
	DownloadURL      string      `json:"download_url"`
	LocalPath        string      `json:"local_path"`
	PlainText        string      `json:"plain_text"`
	HTML             string      `json:"html"`
	HTMLWithCitations string    `json:"html_with_citations"`
	XMLHarvard       string      `json:"xml_harvard"`
	HTMLLawbox       string      `json:"html_lawbox"`
	HTMLColumbia     string      `json:"html_columbia"`
	HTMLAnon2020     string      `json:"html_anon_2020"`
	Extracted        bool        `json:"extracted_by_ocr"`
	AuthorID         int         `json:"author_id"`
	JoinedByIDs      []string    `json:"joined_by_ids"`
}

// Citation Lookup API Types
type CitationLookupRequest struct {
	Text     string `json:"text,omitempty"`
	Volume   string `json:"volume,omitempty"`
	Reporter string `json:"reporter,omitempty"`
	Page     string `json:"page,omitempty"`
}

type CitationLookupResult struct {
	Citation             string    `json:"citation"`
	NormalizedCitations  []string  `json:"normalized_citations"`
	StartIndex          int       `json:"start_index"`
	EndIndex            int       `json:"end_index"`
	Status              int       `json:"status"`
	ErrorMessage        string    `json:"error_message"`
	Clusters            []Cluster `json:"clusters"`
}

type CitationLookupResponse []CitationLookupResult

// Citation Network API Types
type OpinionCitation struct {
	ID            int    `json:"id"`
	ResourceURI   string `json:"resource_uri"`
	CitingOpinion string `json:"citing_opinion"`
	CitedOpinion  string `json:"cited_opinion"`
	Depth         int    `json:"depth"`
}

type OpinionCitationsResponse struct {
	Count    interface{}       `json:"count"`
	Next     string            `json:"next"`
	Previous string            `json:"previous"`
	Results  []OpinionCitation `json:"results"`
}

// StripHTMLTags removes HTML and XML tags from text
func StripHTMLTags(html string) string {
	// First handle &nbsp; which is not in the standard textutils function
	html = strings.ReplaceAll(html, "&nbsp;", " ")
	// Use the centralized HTML cleaning utility
	return textutils.CleanHTML(html)
}

// GetText extracts text from an opinion, checking all possible fields
func (o *Opinion) GetText(keepHTML bool) string {
	// Check fields in priority order
	var content string
	
	// Priority 1: HTML with citations (best formatting)
	if o.HTMLWithCitations != "" {
		content = o.HTMLWithCitations
	} else if o.HTMLLawbox != "" {
		// Priority 2: Lawbox HTML
		content = o.HTMLLawbox
	} else if o.XMLHarvard != "" {
		// Priority 3: Harvard XML
		content = o.XMLHarvard
	} else if o.HTMLColumbia != "" {
		// Priority 4: Columbia HTML
		content = o.HTMLColumbia
	} else if o.HTMLAnon2020 != "" {
		// Priority 5: Anonymous 2020 HTML
		content = o.HTMLAnon2020
	} else if o.HTML != "" {
		// Priority 6: Generic HTML field
		content = o.HTML
	} else if o.PlainText != "" {
		// Priority 7: Plain text (already stripped)
		return o.PlainText
	}
	
	if content == "" {
		return ""
	}
	
	// Return raw HTML/XML if requested
	if keepHTML {
		return content
	}
	
	// Otherwise strip tags and return plain text
	return StripHTMLTags(content)
}

// API Methods
func (c *Client) makeRequest(ctx context.Context, method, endpoint string, params map[string]string) (*http.Response, error) {
	// Build URL with query parameters
	u, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	// Add query parameters
	if params != nil {
		values := url.Values{}
		for key, value := range params {
			if value != "" {
				values.Add(key, value)
			}
		}
		u.RawQuery = values.Encode()
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Token "+c.Token)

	// Make request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

func (c *Client) SearchCases(ctx context.Context, params SearchParams) (*SearchResponse, error) {
	// Convert struct to map for query parameters
	queryParams := make(map[string]string)
	
	// Build the query parameter - citations and general queries both use 'q'
	var queryParts []string
	if params.Query != "" {
		queryParts = append(queryParts, params.Query)
	}
	if params.Citation != "" {
		queryParts = append(queryParts, params.Citation)
	}
	if len(queryParts) > 0 {
		queryParams["q"] = strings.Join(queryParts, " ")
	}

	if params.Type != "" {
		queryParams["type"] = params.Type
	}
	if params.CaseName != "" {
		queryParams["case_name"] = params.CaseName
	}
	if params.Court != "" {
		queryParams["court"] = params.Court
	}
	if params.Judge != "" {
		queryParams["judge"] = params.Judge
	}
	if params.DateFiledAfter != "" {
		queryParams["date_filed_after"] = params.DateFiledAfter
	}
	if params.DateFiledBefore != "" {
		queryParams["date_filed_before"] = params.DateFiledBefore
	}
	if params.PrecedentialStatus != "" {
		queryParams["precedential_status"] = params.PrecedentialStatus
	}
	if params.Page > 0 {
		queryParams["page"] = strconv.Itoa(params.Page)
	}
	if params.PageSize > 0 {
		queryParams["page_size"] = strconv.Itoa(params.PageSize)
	}

	resp, err := c.makeRequest(ctx, "GET", "/search/", queryParams)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result SearchResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// SearchCasesByExactCitation searches for cases by citation
// CourtListener's search API handles citation matching internally
func (c *Client) SearchCasesByExactCitation(ctx context.Context, citation string) (*SearchResponse, error) {
	// Use the regular search with citation parameter
	// CourtListener's API will handle citation matching appropriately
	params := SearchParams{
		Citation: citation,
		PageSize: 20, // Reasonable default page size
	}

	return c.SearchCases(ctx, params)
}

func (c *Client) GetCluster(ctx context.Context, clusterID int) (*Cluster, error) {
	endpoint := fmt.Sprintf("/clusters/%d/", clusterID)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result Cluster
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

func (c *Client) GetOpinion(ctx context.Context, opinionID int) (*Opinion, error) {
	endpoint := fmt.Sprintf("/opinions/%d/", opinionID)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result Opinion
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetOpinionsInCluster retrieves all opinion IDs for a given cluster
func (c *Client) GetOpinionsInCluster(ctx context.Context, clusterID int) ([]int, error) {
	cluster, err := c.GetCluster(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	
	// Extract opinion IDs from URLs
	var opinionIDs []int
	for _, urlStr := range cluster.SubOpinions {
		// Extract ID from URL like "https://www.courtlistener.com/api/rest/v4/opinions/9528178/"
		urlStr = strings.TrimSuffix(urlStr, "/")
		parts := strings.Split(urlStr, "/")
		if len(parts) > 0 {
			if id, err := strconv.Atoi(parts[len(parts)-1]); err == nil {
				opinionIDs = append(opinionIDs, id)
			}
		}
	}
	
	return opinionIDs, nil
}

// GetAllOpinionsText gets all opinions in a cluster and returns their combined text
func (c *Client) GetAllOpinionsText(ctx context.Context, clusterID int, keepHTML bool) (string, error) {
	opinionIDs, err := c.GetOpinionsInCluster(ctx, clusterID)
	if err != nil {
		return "", err
	}
	
	if len(opinionIDs) == 0 {
		return "", fmt.Errorf("no opinions found in cluster %d", clusterID)
	}
	
	var allText strings.Builder
	
	for i, opinionID := range opinionIDs {
		opinion, err := c.GetOpinion(ctx, opinionID)
		if err != nil {
			// Skip opinions we can't retrieve
			continue
		}
		
		text := opinion.GetText(keepHTML)
		if text != "" {
			if i > 0 {
				allText.WriteString("\n\n" + strings.Repeat("=", 60) + "\n\n")
			}
			allText.WriteString(fmt.Sprintf("Opinion ID: %d\n", opinion.ID))
			if opinion.Type != "" {
				allText.WriteString(fmt.Sprintf("Type: %s\n", opinion.Type))
			}
			allText.WriteString("\n" + text)
		}
	}
	
	if allText.Len() == 0 {
		return "", fmt.Errorf("no text content found in any opinions")
	}
	
	return allText.String(), nil
}

// Validation functions
func (c *Client) ValidateCitation(ctx context.Context, text string) ([]string, error) {
	// Simple citation extraction
	citations := []string{}
	
	// Look for patterns like "123 F.3d 456" or "456 U.S. 789"
	words := strings.Fields(text)
	for i := 0; i < len(words)-2; i++ {
		// Check if current word is a number
		if _, err := strconv.Atoi(words[i]); err == nil {
			// Check if next word looks like a reporter abbreviation
			if len(words[i+1]) > 1 && strings.Contains(words[i+1], ".") {
				// Check if word after that is a number
				if _, err := strconv.Atoi(words[i+2]); err == nil {
					citation := fmt.Sprintf("%s %s %s", words[i], words[i+1], words[i+2])
					citations = append(citations, citation)
				}
			}
		}
	}
	
	return citations, nil
}

// LookupCitation uses the CourtListener citation lookup API to find cases by citation
func (c *Client) LookupCitation(ctx context.Context, req CitationLookupRequest) (*CitationLookupResponse, error) {
	// Build request body
	values := url.Values{}
	if req.Text != "" {
		values.Add("text", req.Text)
	}
	if req.Volume != "" {
		values.Add("volume", req.Volume)
	}
	if req.Reporter != "" {
		values.Add("reporter", req.Reporter)
	}
	if req.Page != "" {
		values.Add("page", req.Page)
	}

	// Create POST request
	u, err := url.Parse(c.BaseURL + "/citation-lookup/")
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", u.String(), strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", "Token "+c.Token)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Make request
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result CitationLookupResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetCitationNetwork gets all citations made by a specific opinion (forward citations)
func (c *Client) GetCitationNetwork(ctx context.Context, opinionID int) (*OpinionCitationsResponse, error) {
	// Build query parameters to get cases cited BY this opinion
	queryParams := map[string]string{
		"citing_opinion": fmt.Sprintf("%d", opinionID),
		"page_size":      "100", // Get more results per page
	}

	resp, err := c.makeRequest(ctx, "GET", "/opinions-cited/", queryParams)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result OpinionCitationsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetOpinionsCited gets all opinions that cite a specific opinion (reverse citations)
func (c *Client) GetOpinionsCited(ctx context.Context, opinionID int) (*OpinionCitationsResponse, error) {
	// Build query parameters to get cases that cite this opinion
	queryParams := map[string]string{
		"cited_opinion": fmt.Sprintf("%d", opinionID),
		"page_size":     "100", // Get more results per page
	}

	resp, err := c.makeRequest(ctx, "GET", "/opinions-cited/", queryParams)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result OpinionCitationsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// FetchAllCitations fetches all paginated citation results by following "next" links
func (c *Client) FetchAllCitations(ctx context.Context, direction string, opinionID int) ([]OpinionCitation, error) {
	var allResults []OpinionCitation

	// Build initial query parameters based on direction
	var queryParams map[string]string
	if direction == "forward" {
		queryParams = map[string]string{
			"citing_opinion": fmt.Sprintf("%d", opinionID),
			"page_size":      "100", // Get more results per page
		}
	} else { // reverse
		queryParams = map[string]string{
			"cited_opinion": fmt.Sprintf("%d", opinionID),
			"page_size":     "100", // Get more results per page
		}
	}

	// Start with initial request
	url := "/opinions-cited/"

	for {
		var resp *http.Response
		var err error

		if url == "/opinions-cited/" {
			// First request using makeRequest with query params
			resp, err = c.makeRequest(ctx, "GET", url, queryParams)
		} else {
			// Subsequent requests use the full URL from "next"
			req, reqErr := http.NewRequestWithContext(ctx, "GET", url, nil)
			if reqErr != nil {
				return nil, fmt.Errorf("failed to create request: %w", reqErr)
			}
			req.Header.Set("Authorization", "Token "+c.Token)
			req.Header.Set("User-Agent", "CourtListener-MCP-Client/1.0")

			resp, err = c.HTTPClient.Do(req)
		}

		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		var result OpinionCitationsResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}

		// Add results from this page
		allResults = append(allResults, result.Results...)

		// Check if there are more pages
		if result.Next == "" {
			break // No more pages
		}

		// Set up for next iteration
		url = result.Next
	}

	return allResults, nil
}

// Compile-time check to ensure Client implements CourtListenerAPI
var _ CourtListenerAPI = (*Client)(nil)
