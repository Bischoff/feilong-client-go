/**
  Copyright Contributors to the Feilong Project.

  SPDX-License-Identifier: Apache-2.0
**/

package feilong

import (
	"fmt"
	"bytes"
	"errors"
	"io/ioutil"
	"net/http"
	"time"
)

const defaultConnector string = "localhost:35000"
const defaultTimeout time.Duration = 300 * time.Second

type Client struct {
	Host		string
	HTTPClient	*http.Client
	Token		*string
}

func NewClient(connector *string, timeout *time.Duration) (*Client) {
	h := defaultConnector
	if connector != nil {
		h = *connector
	}

	t := defaultTimeout
	if timeout != nil {
		t = *timeout
	}

	c := Client{
		HTTPClient:	&http.Client{Timeout: t},
		Host:		h,
		Token:		nil,
	}

	return &c
}

// Error returned when Feilong answers with an HTTP status other than 200
type APIError struct {
	StatusCode	int
	Body		string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("HTTP status: %d, body: %s", e.StatusCode, e.Body)
}

// HTTP 400, for example an invalid parameter
func IsBadRequest(err error) bool {
	return isStatus(err, http.StatusBadRequest)
}

// HTTP 401, for example an expired token
func IsUnauthorized(err error) bool {
	return isStatus(err, http.StatusUnauthorized)
}

// HTTP 404, for example a guest that does not exist
func IsNotFound(err error) bool {
	return isStatus(err, http.StatusNotFound)
}

// HTTP 409, for example a guest that is not in the right power state
func IsConflict(err error) bool {
	return isStatus(err, http.StatusConflict)
}

// HTTP 501, a function that is not implemented on this z/VM system
func IsNotImplemented(err error) bool {
	return isStatus(err, http.StatusNotImplemented)
}

// HTTP 503, a service that is temporarily unavailable
func IsServiceUnavailable(err error) bool {
	return isStatus(err, http.StatusServiceUnavailable)
}


// For internal use
func (c *Client) doRequest(method string, path string, params []byte) ([]byte, error) {
	url := c.Host + path
	reader := bytes.NewReader(params)
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil, err
	}

	contentType := "application/json"
	if method == "PUT" && path == "/files" {
		contentType = "application/octet-stream"
	}
	req.Header.Add("Content-Type", contentType)

	if c.Token != nil {
		if method == "POST" && path == "/token" {
			req.Header.Add("X-Admin-Token", *c.Token)
		} else {
			req.Header.Add("X-Auth-Token", *c.Token)
		}
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, &APIError{ StatusCode: res.StatusCode, Body: string(body) }
	}

	if c.Token != nil {
		if method == "POST" && path == "/token" {
			*c.Token = res.Header.Get("X-Auth-Token")
		}
	}

	return body, nil
}

func isStatus(err error, status int) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == status
}
