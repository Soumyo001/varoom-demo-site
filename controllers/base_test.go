package controllers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"varoom/models"
)

var appOnce sync.Once

func startApp() {
	appOnce.Do(func() {
		beego.BConfig.WebConfig.ViewsPath = "../views"
		beego.AddFuncMap("imageURL", func(name string) string { return "/img/" + name })
		if err := beego.AddViewPath("../views"); err != nil {
			panic(err)
		}

		beego.ErrorController(&ErrorController{})

		beego.Router("/", &IndexController{}, "get:Get")
		beego.Router("/search", &SearchController{}, "get:Get")

		page := &ActivitiesController{}
		beego.Router("/activities/*", page, "get:Get")
		beego.Router("/activities", page, "get:Get")
		beego.Router("/activities/", page, "get:Get")

		api := &ActivitiesAPIController{}
		beego.Router("/api/v1/get-activities/:location", api, "get:Get")
		beego.Router("/api/v1/get-activities", api, "get:Get")
		beego.Router("/api/v1/get-activities/", api, "get:Get")
	})
}

func do(method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	beego.BeeApp.Handlers.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

type sourceMock struct{ mock.Mock }

func (m *sourceMock) Get(ctx context.Context, location string) (models.ActivitiesResponse, error) {
	args := m.Called(location)
	return args.Get(0).(models.ActivitiesResponse), args.Error(1)
}

type fetcherMock struct{ mock.Mock }

func (m *fetcherMock) LookupLocation(ctx context.Context, keyword string) (string, error) {
	args := m.Called(keyword)
	return args.String(0), args.Error(1)
}

func (m *fetcherMock) GetCategory(ctx context.Context, slug string) (models.CategoryResponse, error) {
	args := m.Called(slug)
	return args.Get(0).(models.CategoryResponse), args.Error(1)
}

const validConf = `
[APP]
appname = varoom
httpport = 8090
runmode = dev
autorender = true
copyrequestbody = true
enabledocs = false

[API]
X-Api-Key = test-key

[TRAVELAPI]
travelapi_base_url = http://travel.test/v1/
travelapi_origin = varoom.com
travelapi_timeout_seconds = 10

[INTERNALAPI]
internal_api_host = http://127.0.0.1
internal_api_timeout_seconds = 25

[IMAGES]
image_base_url = http://img.test/640x417
image_token_base_url = http://img.test/jpg/640x417
`

type BaseSuite struct {
	suite.Suite
}

func TestBaseSuite(t *testing.T) {
	suite.Run(t, new(BaseSuite))
}

// loadConf writes conf to a temp file, loads it into Beego and runs LoadConfig.
func (s *BaseSuite) loadConf(conf string) (*Config, error) {
	path := filepath.Join(s.T().TempDir(), "app.conf")
	s.Require().NoError(os.WriteFile(path, []byte(conf), 0o600))
	s.Require().NoError(beego.LoadAppConfig("ini", path))
	return LoadConfig()
}

func (s *BaseSuite) TestLoadConfig() {
	cfg, err := s.loadConf(validConf)

	s.Require().NoError(err)
	s.Equal(8090, cfg.HTTPPort)
	s.Equal("http://travel.test/v1", cfg.TravelAPIBaseURL, "trailing slash is trimmed")
	s.Equal("http://127.0.0.1:8090", cfg.InternalAPIBaseURL, "internal API shares the app port")
	s.Equal(10*time.Second, cfg.TravelAPITimeout)
	s.Equal(25*time.Second, cfg.InternalAPITimeout)

	s.Equal(8090, beego.BConfig.Listen.HTTPPort, "[APP] is copied into Beego")
	s.Equal("dev", beego.BConfig.RunMode)
}

func (s *BaseSuite) TestLoadConfigListsMissingKeys() {
	conf := strings.Replace(validConf, "travelapi_origin = varoom.com", "", 1)
	conf = strings.Replace(conf, "X-Api-Key = test-key", "", 1)

	_, err := s.loadConf(conf)

	s.Require().Error(err)
	s.Contains(err.Error(), `"TRAVELAPI::travelapi_origin"`)
	s.Contains(err.Error(), `"API::X-Api-Key"`)
}

func (s *BaseSuite) TestLoadConfigRejectsShortInternalTimeout() {
	conf := strings.Replace(validConf, "internal_api_timeout_seconds = 25", "internal_api_timeout_seconds = 20", 1)

	_, err := s.loadConf(conf)

	s.Require().Error(err)
	s.Contains(err.Error(), "must be greater than twice")
}

func (s *BaseSuite) TestValidateLocation() {
	s.Empty(validateLocation("destin"))
	s.NotEmpty(validateLocation(""))
	s.NotEmpty(validateLocation(strings.Repeat("a", maxLocationLength+1)))
	s.Empty(validateLocation(strings.Repeat("ä", maxLocationLength)), "length counts characters, not bytes")
}

func (s *BaseSuite) TestAwaitReturnsResult() {
	ch := make(chan asyncResult[string], 1)
	ch <- asyncResult[string]{data: "usa/florida/destin"}

	got, err := await(context.Background(), ch)

	s.NoError(err)
	s.Equal("usa/florida/destin", got)
}

func (s *BaseSuite) TestAwaitStopsWhenClientLeaves() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := await(ctx, make(chan asyncResult[string]))

	s.True(errors.Is(err, context.Canceled))
}

func (s *BaseSuite) TestWriteJSON() {
	startApp()
	rec := do(http.MethodGet, "/api/v1/get-activities/")

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Contains(rec.Header().Get("Content-Type"), "application/json")
	s.JSONEq(`{"error":"location is required"}`, rec.Body.String())
}
