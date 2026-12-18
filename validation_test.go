package operator

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestPathIDsAreEscaped(t *testing.T) {
	t.Parallel()
	cases := []struct{ id, path string }{
		{"../devices", "/v1/teams/team_1/devices/..%2Fdevices"},
		{"abc?x=1", "/v1/teams/team_1/devices/abc%3Fx=1"},
		{"abc#frag", "/v1/teams/team_1/devices/abc%23frag"},
		{"a/b", "/v1/teams/team_1/devices/a%2Fb"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			t.Parallel()
			var got *http.Request
			c := newTestClient(t, func(req *http.Request) (*http.Response, error) {
				got = req
				return jsonResponse(200, `{"data":{}}`), nil
			})
			if _, err := c.GetDevice(context.Background(), tc.id); err != nil {
				t.Fatal(err)
			}
			if p := got.URL.EscapedPath(); p != tc.path {
				t.Errorf("path = %q, want %q", p, tc.path)
			}
			if got.URL.RawQuery != "" || got.URL.Fragment != "" {
				t.Errorf("query %q, fragment %q: want none", got.URL.RawQuery, got.URL.Fragment)
			}
		})
	}
}

func TestDotAndEmptyIDsAreRefused(t *testing.T) {
	t.Parallel()
	calls := []struct {
		name string
		call func(c *Client) error
		opts []Option
	}{
		{"device ..", func(c *Client) error { _, err := c.GetDevice(context.Background(), ".."); return err }, nil},
		{"device .", func(c *Client) error { _, err := c.GetDevice(context.Background(), "."); return err }, nil},
		{"device empty", func(c *Client) error { _, err := c.GetDevice(context.Background(), ""); return err }, nil},
		{"member ..", func(c *Client) error { _, err := c.GetTeamMember(context.Background(), "team_1", ".."); return err }, nil},
		{"team ..", func(c *Client) error { return c.DeleteTeam(context.Background(), "..") }, nil},
		{"session ..", func(c *Client) error { _, err := c.GetSession(context.Background(), ".."); return err }, nil},
		{"client team ..", func(c *Client) error { _, err := c.ListDevices(context.Background(), "", 0); return err }, []Option{WithTeam("..")}},
		{"events team ..", func(c *Client) error { _, err := c.ReadEvents(context.Background(), 1); return err }, []Option{WithTeam("..")}},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sent := false
			c := newTestClient(t, func(*http.Request) (*http.Response, error) {
				sent = true
				return jsonResponse(200, `{"data":{}}`), nil
			}, tc.opts...)
			if err := tc.call(c); !errors.Is(err, ErrInvalidID) {
				t.Fatalf("err = %v, want ErrInvalidID", err)
			}
			if sent {
				t.Fatal("request was sent")
			}
		})
	}
}

// endless is a body that never ends.
type endless struct{}

func (endless) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	return len(p), nil
}

func TestEndlessResponseIsBounded(t *testing.T) {
	t.Parallel()
	c := newTestClient(t, func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(endless{}), Header: make(http.Header)}, nil
	})
	if _, err := c.GetDevice(context.Background(), "dev_1"); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("err = %v, want ErrResponseTooLarge", err)
	}
}

func TestBaseURLMustBeHTTPS(t *testing.T) {
	t.Parallel()
	cases := []struct {
		url      string
		insecure bool
		ok       bool
	}{
		{"https://api.example", false, true},
		{"http://127.0.0.1:8080", false, true},
		{"http://localhost:3000/", false, true},
		{"http://[::1]:9000", false, true},
		{"http://api.example", true, false},
		{"http://10.0.0.1", true, false},
		{"ftp://api.example", true, false},
		{"https://", false, false},
		{"not a url", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.url, func(t *testing.T) {
			t.Parallel()
			_, err := New("qm_tok_sel.ver", WithBaseURL(tc.url))
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v, want ok=%v", err, tc.ok)
			}
			if errors.Is(err, ErrInsecureBaseURL) != tc.insecure {
				t.Fatalf("err = %v, want ErrInsecureBaseURL=%v", err, tc.insecure)
			}
		})
	}
}
