package dst

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const baseURL = "https://api.statbank.dk/v1"

// Client is the interface for all DST API operations.
type Client interface {
	Subjects(lang string) ([]Subject, error)
	Tables(lang, subjectID string) ([]Table, error)
	TableInfo(lang, tableID string) (*TableInfo, error)
	Data(req DataRequest) (*DataResponse, error)
}

// APIError is returned when the DST API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("DST API error %d: %s", e.StatusCode, e.Body)
}

type httpClient struct {
	http *http.Client
}

// NewClient returns a new DST API client.
func NewClient() Client {
	return &httpClient{
		http: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *httpClient) Subjects(lang string) ([]Subject, error) {
	u := fmt.Sprintf("%s/subjects?lang=%s&format=JSON", baseURL, url.QueryEscape(lang))
	var subjects []Subject
	if err := c.get(u, &subjects); err != nil {
		return nil, err
	}
	return subjects, nil
}

func (c *httpClient) Tables(lang, subjectID string) ([]Table, error) {
	u := fmt.Sprintf("%s/tables?lang=%s&format=JSON", baseURL, url.QueryEscape(lang))
	if subjectID != "" {
		u += "&subjects=" + url.QueryEscape(subjectID)
	}
	var tables []Table
	if err := c.get(u, &tables); err != nil {
		return nil, err
	}
	return tables, nil
}

func (c *httpClient) TableInfo(lang, tableID string) (*TableInfo, error) {
	u := fmt.Sprintf("%s/tableinfo/%s?lang=%s&format=JSON", baseURL, url.PathEscape(tableID), url.QueryEscape(lang))
	var info TableInfo
	if err := c.get(u, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (c *httpClient) Data(req DataRequest) (*DataResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("encoding request: %w", err)
	}

	resp, err := c.http.Post(baseURL+"/data", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("POST /data: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var data DataResponse
	if err := json.Unmarshal(respBody, &data); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &data, nil
}

func (c *httpClient) get(u string, dst any) error {
	resp, err := c.http.Get(u)
	if err != nil {
		return fmt.Errorf("GET %s: %w", u, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}
