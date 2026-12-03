// Package clickhouse reads a ClickHouse server over its HTTP interface.
//
// **The interface is HTTP**, so there is no client to install and no port to
// publish: the events are asked for over the same address the application
// uses.
package clickhouse

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// The server to ask.
type Server struct {
	// The HTTP interface, e.g. http://localhost:8123.
	URL string
	// The user (ClickHouse's default has no user).
	User string
	// The password.
	Password string
}

// Export a query's rows as a CSV file.
//
// **The query is the body** — it is longer than an address can carry, and
// the server reads it from the body when the method is POST.
func (s Server) Export(query string, path string) error {
	if s.URL == "" {
		return fmt.Errorf("there is no ClickHouse to ask")
	}
	endpoint, err := url.Parse(s.URL)
	if err != nil {
		return err
	}
	endpoint.Path = strings.TrimSuffix(endpoint.Path, "/") + "/"

	request, err := http.NewRequest(http.MethodPost, endpoint.String(), strings.NewReader(query))
	if err != nil {
		return err
	}
	if s.User != "" {
		request.SetBasicAuth(s.User, s.Password)
	}
	client := &http.Client{Timeout: 30 * time.Minute}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("asking ClickHouse: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		return fmt.Errorf(
			"ClickHouse answered %s:\n%s",
			response.Status,
			strings.TrimSpace(string(body)),
		)
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := io.Copy(file, response.Body); err != nil {
		return err
	}
	return nil
}
