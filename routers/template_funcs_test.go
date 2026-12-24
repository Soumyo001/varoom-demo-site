package routers

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type ImageURLSuite struct {
	suite.Suite
	fileBase  string
	tokenBase string
}

func TestImageURLSuite(t *testing.T) {
	suite.Run(t, new(ImageURLSuite))
}

func (s *ImageURLSuite) SetupTest() {
	s.fileBase = "https://img.example/640x417"
	s.tokenBase = "https://img.example/jpg/640x417"
}

func (s *ImageURLSuite) imageURL(name string) string {
	return buildImageURL(name, s.fileBase, s.tokenBase)
}

func (s *ImageURLSuite) TestEmptyName() {
	s.Empty(s.imageURL(""))
	s.Empty(s.imageURL("   "))
}

func (s *ImageURLSuite) TestFileNames() {
	s.Equal(s.fileBase+"/luxury-beach-front-0.jpg", s.imageURL("luxury-beach-front-0.jpg"))
	s.Equal(s.fileBase+"/PHOTO.JPG", s.imageURL("PHOTO.JPG"))
	s.Equal(s.fileBase+"/beach%20house.png", s.imageURL("beach house.png"))
}

func (s *ImageURLSuite) TestTokens() {
	s.Equal(s.tokenBase+"/AzRT8xsWDLcMZ8v6cm_eS-xh=", s.imageURL("AzRT8xsWDLcMZ8v6cm_eS-xh="))
}

func (s *ImageURLSuite) TestFullURLIsKept() {
	s.Equal("https://cdn.example/full/url.jpg", s.imageURL("https://cdn.example/full/url.jpg"))
}
