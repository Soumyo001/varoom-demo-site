package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"varoom/models"
	"varoom/services/travelapi"
)

var destinCategory = models.CategoryResponse{
	GeoInfo: models.CategoryGeoInfo{
		ShortName:    "Destin",
		Name:         "Destin, Florida, USA",
		LocationSlug: "usa/florida/destin",
	},
	Result: models.CategoryResult{
		Count: 1,
		Items: []models.CategoryItem{{
			ID:        "HA-1",
			Published: true,
			Property:  models.ItemProperty{PropertyName: "Luxury Beach Front", Price: 300.33},
		}},
	},
}

type ActivitiesAPISuite struct {
	suite.Suite
	travel *fetcherMock
}

func TestActivitiesAPISuite(t *testing.T) {
	suite.Run(t, new(ActivitiesAPISuite))
}

func (s *ActivitiesAPISuite) SetupSuite() {
	startApp()
}

func (s *ActivitiesAPISuite) SetupTest() {
	s.travel = new(fetcherMock)
	SetActivitiesFetcher(s.travel)
}

func (s *ActivitiesAPISuite) TearDownTest() {
	s.travel.AssertExpectations(s.T())
}

func (s *ActivitiesAPISuite) TestKeyword() {
	s.travel.On("LookupLocation", "destin").Return("usa/florida/destin", nil)
	s.travel.On("GetCategory", "usa/florida/destin").Return(destinCategory, nil)

	rec := do(http.MethodGet, "/api/v1/get-activities/destin")

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Header().Get("Content-Type"), "application/json")

	var got models.ActivitiesResponse
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.Equal("destin", got.Location)
	s.Equal("Destin", got.LocationName)
	s.Equal("usa/florida/destin", got.LocationSlug)
	s.Require().Len(got.Activities, 1)
	s.Equal("Luxury Beach Front", got.Activities[0].Name)
}

func (s *ActivitiesAPISuite) TestSlugSkipsLookup() {
	s.travel.On("GetCategory", "usa:florida:destin").Return(destinCategory, nil)

	rec := do(http.MethodGet, "/api/v1/get-activities/usa:florida:destin")

	s.Equal(http.StatusOK, rec.Code)
	s.travel.AssertNotCalled(s.T(), "LookupLocation", mock.Anything)
}

func (s *ActivitiesAPISuite) TestNoActivitiesLeft() {
	empty := destinCategory
	empty.Result.Items = nil
	s.travel.On("GetCategory", "usa:florida:destin").Return(empty, nil)

	rec := do(http.MethodGet, "/api/v1/get-activities/usa:florida:destin")

	s.Equal(http.StatusNotFound, rec.Code)
	s.JSONEq(`{"error":"no activities found for this location"}`, rec.Body.String())
}

func (s *ActivitiesAPISuite) TestLookupErrors() {
	cases := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"unknown place", travelapi.ErrLocationNotFound, http.StatusNotFound, "location not found"},
		{"timeout", travelapi.ErrTimeout, http.StatusGatewayTimeout, "travel service timed out"},
		{"bad json", travelapi.ErrInvalidResponse, http.StatusBadGateway, "travel service returned an invalid response"},
		{"server error", &travelapi.StatusError{Endpoint: "/v1/location", StatusCode: 500}, http.StatusBadGateway, "travel service is unavailable"},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			s.travel = new(fetcherMock)
			SetActivitiesFetcher(s.travel)
			s.travel.On("LookupLocation", "zzzzqqq").Return("", fmt.Errorf("%w: zzzzqqq", tc.err))

			rec := do(http.MethodGet, "/api/v1/get-activities/zzzzqqq")

			s.Equal(tc.status, rec.Code)
			s.JSONEq(fmt.Sprintf(`{"error":%q}`, tc.message), rec.Body.String())
			s.travel.AssertNotCalled(s.T(), "GetCategory", mock.Anything)
		})
	}
}

func (s *ActivitiesAPISuite) TestCategoryNotFound() {
	s.travel.On("GetCategory", "usa:florida:nowhere").Return(models.CategoryResponse{}, travelapi.ErrNoActivities)

	rec := do(http.MethodGet, "/api/v1/get-activities/usa:florida:nowhere")

	s.Equal(http.StatusNotFound, rec.Code)
	s.JSONEq(`{"error":"no activities found for this location"}`, rec.Body.String())
}
