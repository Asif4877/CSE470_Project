package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SupabaseStorage struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewSupabaseStorage(supabaseURL, publishableKey string) *SupabaseStorage {
	return &SupabaseStorage{
		baseURL: strings.TrimRight(supabaseURL, "/"),
		apiKey:  publishableKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *SupabaseStorage) validateConfiguration() error {
	if s.baseURL == "" {
		return fmt.Errorf("Supabase URL is not configured")
	}

	if s.apiKey == "" {
		return fmt.Errorf("Supabase publishable key is not configured")
	}

	return nil
}

// escapedObjectPath escapes each path segment separately.
// The slash separators remain intact.
func escapedObjectPath(objectPath string) (string, error) {
	objectPath = strings.TrimSpace(objectPath)

	if objectPath == "" {
		return "", fmt.Errorf("storage object path is empty")
	}

	parts := strings.Split(objectPath, "/")
	escapedParts := make([]string, 0, len(parts))

	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid storage object path")
		}

		escapedParts = append(escapedParts, url.PathEscape(part))
	}

	return strings.Join(escapedParts, "/"), nil
}

func (s *SupabaseStorage) objectURL(bucket, objectPath string) (string, error) {
	if err := s.validateConfiguration(); err != nil {
		return "", err
	}

	if strings.TrimSpace(bucket) == "" {
		return "", fmt.Errorf("storage bucket is empty")
	}

	escapedPath, err := escapedObjectPath(objectPath)
	if err != nil {
		return "", err
	}

	return s.baseURL +
		"/storage/v1/object/" +
		url.PathEscape(bucket) +
		"/" +
		escapedPath, nil
}

func (s *SupabaseStorage) doRequest(
	ctx context.Context,
	method string,
	endpoint string,
	accessToken string,
	contentType string,
	body io.Reader,
) ([]byte, error) {

	if err := s.validateConfiguration(); err != nil {
		return nil, err
	}

	if strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("authenticated user token is missing")
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		endpoint,
		body,
	)
	if err != nil {
		return nil, fmt.Errorf("create Storage request: %w", err)
	}

	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	response, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("communicate with Supabase Storage: %w", err)
	}
	defer response.Body.Close()

	responseBody, readErr := io.ReadAll(
		io.LimitReader(response.Body, 64*1024),
	)
	if readErr != nil {
		return nil, fmt.Errorf("read Storage response: %w", readErr)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"Supabase Storage returned HTTP %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(responseBody)),
		)
	}

	return responseBody, nil
}

// Upload stores a file in the specified private bucket.
func (s *SupabaseStorage) Upload(
	ctx context.Context,
	accessToken string,
	bucket string,
	objectPath string,
	contentType string,
	fileData []byte,
) error {

	endpoint, err := s.objectURL(bucket, objectPath)
	if err != nil {
		return err
	}

	_, err = s.doRequest(
		ctx,
		http.MethodPost,
		endpoint,
		accessToken,
		contentType,
		bytes.NewReader(fileData),
	)
	if err != nil {
		return fmt.Errorf("upload Storage object: %w", err)
	}

	return nil
}

// Delete removes an object from a bucket.
func (s *SupabaseStorage) Delete(
	ctx context.Context,
	accessToken string,
	bucket string,
	objectPath string,
) error {

	if err := s.validateConfiguration(); err != nil {
		return err
	}

	if strings.TrimSpace(bucket) == "" {
		return fmt.Errorf("storage bucket is empty")
	}

	escapedPath, err := escapedObjectPath(objectPath)
	if err != nil {
		return err
	}

	endpoint := s.baseURL +
		"/storage/v1/object/" +
		url.PathEscape(bucket)

	requestBody := struct {
		Prefixes []string `json:"prefixes"`
	}{
		Prefixes: []string{unescapePathForStorage(escapedPath)},
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("encode Storage delete request: %w", err)
	}

	_, err = s.doRequest(
		ctx,
		http.MethodDelete,
		endpoint,
		accessToken,
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("delete Storage object: %w", err)
	}

	return nil
}

// Supabase expects the original object path in the prefixes array.
func unescapePathForStorage(escapedPath string) string {
	decoded, err := url.PathUnescape(escapedPath)
	if err != nil {
		return escapedPath
	}
	return decoded
}

type signedURLResponse struct {
	SignedURL string `json:"signedURL"`
}

// CreateSignedURL generates a temporary link for downloading a private object.
func (s *SupabaseStorage) CreateSignedURL(
	ctx context.Context,
	accessToken string,
	bucket string,
	objectPath string,
	expiresIn int,
) (string, error) {

	if expiresIn < 1 || expiresIn > 3600 {
		return "", fmt.Errorf("signed URL expiration must be between 1 and 3600 seconds")
	}

	if err := s.validateConfiguration(); err != nil {
		return "", err
	}

	escapedPath, err := escapedObjectPath(objectPath)
	if err != nil {
		return "", err
	}

	endpoint := s.baseURL +
		"/storage/v1/object/sign/" +
		url.PathEscape(bucket) +
		"/" +
		escapedPath

	requestBody := struct {
		ExpiresIn int `json:"expiresIn"`
	}{
		ExpiresIn: expiresIn,
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("encode signed URL request: %w", err)
	}

	responseBody, err := s.doRequest(
		ctx,
		http.MethodPost,
		endpoint,
		accessToken,
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("create signed URL: %w", err)
	}

	var result signedURLResponse
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return "", fmt.Errorf("decode signed URL response: %w", err)
	}

	if result.SignedURL == "" {
		return "", fmt.Errorf("Supabase returned an empty signed URL")
	}

	// Supabase may return either a relative or absolute signed URL.
	if strings.HasPrefix(result.SignedURL, "https://") ||
		strings.HasPrefix(result.SignedURL, "http://") {
		return result.SignedURL, nil
	}

	if strings.HasPrefix(result.SignedURL, "/storage/v1/") {
		return s.baseURL + result.SignedURL, nil
	}

	if strings.HasPrefix(result.SignedURL, "/object/") {
		return s.baseURL + "/storage/v1" + result.SignedURL, nil
	}

	if strings.HasPrefix(result.SignedURL, "object/") {
		return s.baseURL + "/storage/v1/" + result.SignedURL, nil
	}

	return "", fmt.Errorf("Supabase returned an unexpected signed URL format")
}
