package client

import (
	"bytes"
	"io"
	"net/http"
	"strings"
)

type Response struct {
	Status  string
	Headers map[string]string
	Body    string
}

func SendRequest(method, url, data string, headers map[string]string) (*Response, error) {
	var body *bytes.Reader
	if data != "" {
		body = bytes.NewReader([]byte(data))
	} else {
		body = bytes.NewReader([]byte{})
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	respBody, _ := io.ReadAll(res.Body)
	respHeaders := make(map[string]string)
	for k, v := range res.Header {
		respHeaders[k] = strings.Join(v, ", ")
	}
	return &Response{
		Status:  res.Status,
		Headers: respHeaders,
		Body:    string(respBody),
	}, nil
}
