package httputil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"foundation"
	"io"
	"net/http"
	"net/url"
)

func GetJsonBody[T any](path string, reqSet ...func(*http.Request)) (*T, error) {
	v := new(T)
	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	for _, set := range reqSet {
		set(req)
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	buffer, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(buffer, v); err != nil {
		foundation.Error("GetJsonBody Failed to decode json:", "body", string(buffer))
		return nil, err
	}
	return v, nil
}

func PostJsonBody[T any](path string, body map[string]any) (*T, error) {
	v := new(T)

	// 將 map 序列化為 JSON
	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	res, err := http.Post(path, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	buffer, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(buffer, v); err != nil {
		foundation.Error("PostJsonBody Failed to decode json:", "body", string(buffer))
		return nil, err
	}
	return v, nil
}

// DoPostRequest 提供塞入header的需求，且支援json、form兩種打POST的方式
func DoPostRequest[T any](
	path string,
	body map[string]any,
	header map[string]string,
	reqSet ...func(*http.Request),
) (*T, error) {
	var req *http.Request
	var err error

	contentType, _ := header["Content-Type"]
	switch contentType {
	case "application/json":
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		req, err = http.NewRequest("POST", path, bytes.NewBuffer(jsonData))
	case "application/x-www-form-urlencoded":
		form := url.Values{}
		for k, v := range body {
			if v != "" {
				form.Set(k, fmt.Sprintf("%v", v))
			}
		}
		req, err = http.NewRequest("POST", path, bytes.NewBufferString(form.Encode()))
	default:
		return nil, fmt.Errorf("unsupported Content-Type: %s", contentType)
	}

	if err != nil {
		return nil, err
	}

	for k, v := range header {
		req.Header.Set(k, v)
	}

	for _, set := range reqSet {
		set(req)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP error: %d - %s", resp.StatusCode, string(result))
	}

	v := new(T)
	if err := json.Unmarshal(result, v); err != nil {
		foundation.Error("PostJsonBody Failed to decode json body: ", string(result))
		return nil, err
	}

	return v, nil
}

func SetJwtToken(token string) func(*http.Request) {
	return func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}
