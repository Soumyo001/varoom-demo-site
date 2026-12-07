package travelapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const locationDestin = `{"Keyword":"destin","GeoInfo":{"City":"Destin","LocationSlug":"usa/florida/destin","LocationType":"locality","Slug":"usa/florida/destin"}}`

const locationMiss = `{"Message":"keyword data not found"}`

const categoryDestin = `{"Success":true,
 "GeoInfo":{"ActivityCount":368,"Name":"Destin, Florida, USA","ShortName":"Destin","LocationSlug":"usa/florida/destin","LocationType":"city",
  "Breadcrumbs":[{"Name":"USA","Slug":"usa"},{"Name":"Florida","Slug":"usa/florida"},{"Name":"Destin","Slug":"usa/florida/destin"}]},
 "Result":{"Count":11594,"AverageRating":9.87,"Items":[
  {"ID":"HA-1","Published":true,"GeoInfo":{"Display":"Destin, Florida, United States"},
   "Property":{"PropertyName":"Luxury Beach Front","Price":300.33,"ReviewScore":10,"Counts":{"Reviews":276},"FeatureImage":"luxury-beach-front-0.jpg"},
   "Partner":{"URL":"https://example.com/book/1"}},
  {"ID":"EP-2","Published":true,"Property":{"PropertyName":"No Reviews Yet","Price":350.73}}
 ]}}`

const categoryEmpty = `{"Success":true,"GeoInfo":{"ShortName":"Nowhere"},"Result":{"Count":0,"Items":[]}}`

type fakeAPI struct {
	location     string
	locationCode int
	category     string
	categoryCode int
	delay        time.Duration
	gotSlugPath  atomic.Value // string
	gotOrigin    atomic.Value // string
}

func (f *fakeAPI) server(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.delay > 0 {
			select {
			case <-time.After(f.delay):
			case <-r.Context().Done():
				return
			}
		}
		switch {
		case r.URL.Path == "/v1/location":
			w.WriteHeader(orDefault(f.locationCode))
			_, _ = w.Write([]byte(f.location))
		case strings.HasPrefix(r.URL.Path, "/v1/category/details/"):
			f.gotSlugPath.Store(r.URL.Path)
			f.gotOrigin.Store(r.Header.Get("Origin"))
			if r.Header.Get("Origin") != "varoom.com" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.WriteHeader(orDefault(f.categoryCode))
			_, _ = w.Write([]byte(f.category))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func orDefault(code int) int {
	if code == 0 {
		return http.StatusOK
	}
	return code
}

func newTestClient(srv *httptest.Server, timeout time.Duration) *Client {
	return NewClient(srv.URL+"/v1/", "varoom.com", timeout)
}

func TestToCategorySlug(t *testing.T) {
	cases := map[string]string{
		"usa":                "usa",
		"usa/florida/destin": "usa:florida:destin",
		"a/b/c/d":            "a:b:c:d",
	}
	for in, want := range cases {
		if got := ToCategorySlug(in); got != want {
			t.Errorf("ToCategorySlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGetActivities_Success(t *testing.T) {
	f := &fakeAPI{location: locationDestin, category: categoryDestin}
	c := newTestClient(f.server(t), 2*time.Second)

	res, err := c.GetActivities(context.Background(), "destin")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := f.gotSlugPath.Load(); got != "/v1/category/details/usa:florida:destin" {
		t.Errorf("category path = %v, want slug with ':'", got)
	}
	if got := f.gotOrigin.Load(); got != "varoom.com" {
		t.Errorf("Origin header = %v, want varoom.com", got)
	}
	if res.LocationName != "Destin" || len(res.Activities) != 2 || len(res.Breadcrumbs) != 3 {
		t.Errorf("unexpected mapping: name=%q activities=%d crumbs=%d",
			res.LocationName, len(res.Activities), len(res.Breadcrumbs))
	}
	if res.Activities[1].ReviewScore != 0 || res.Activities[1].RatingLabel != "" {
		t.Errorf("item without reviews should have zero score and empty label")
	}
}

func TestGetActivities_Errors(t *testing.T) {
	tests := []struct {
		name    string
		api     *fakeAPI
		timeout time.Duration
		want    error
	}{
		{"location miss (200 + Message)", &fakeAPI{location: locationMiss}, time.Second, ErrLocationNotFound},
		{"location miss (404)", &fakeAPI{location: locationMiss, locationCode: 404}, time.Second, ErrLocationNotFound},
		{"location 500", &fakeAPI{location: "oops", locationCode: 500}, time.Second, ErrUpstream},
		{"location invalid JSON", &fakeAPI{location: "<html>not json"}, time.Second, ErrInvalidResponse},
		{"category 503", &fakeAPI{location: locationDestin, category: "", categoryCode: 503}, time.Second, ErrUpstream},
		{"category invalid JSON", &fakeAPI{location: locationDestin, category: `{"Result":`}, time.Second, ErrInvalidResponse},
		{"category empty items", &fakeAPI{location: locationDestin, category: categoryEmpty}, time.Second, ErrNoActivities},
		{"slow upstream -> timeout", &fakeAPI{location: locationDestin, category: categoryDestin, delay: 500 * time.Millisecond}, 100 * time.Millisecond, ErrTimeout},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(tt.api.server(t), tt.timeout)
			_, err := c.GetActivities(context.Background(), "destin")
			if !errors.Is(err, tt.want) {
				t.Fatalf("got error %v, want %v", err, tt.want)
			}
		})
	}
}

func TestGetActivities_StatusErrorKeepsCode(t *testing.T) {
	f := &fakeAPI{location: "x", locationCode: http.StatusBadGateway}
	c := newTestClient(f.server(t), time.Second)

	_, err := c.GetActivities(context.Background(), "destin")
	var se *StatusError
	if !errors.As(err, &se) || se.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected *StatusError with 502, got %v", err)
	}
}
