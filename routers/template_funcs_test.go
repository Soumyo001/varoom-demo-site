package routers

import "testing"

func TestBuildImageURL(t *testing.T) {
	const (
		file  = "https://img.example/640x417"
		token = "https://img.example/jpg/640x417"
	)
	cases := map[string]string{
		"":                                 "",
		"  ":                               "",
		"luxury-beach-front-0.jpg":         file + "/luxury-beach-front-0.jpg",
		"PHOTO.JPG":                        file + "/PHOTO.JPG",
		"AzRT8xsWDLcMZ8v6cm_eS-xh=":        token + "/AzRT8xsWDLcMZ8v6cm_eS-xh=",
		"https://cdn.example/full/url.jpg": "https://cdn.example/full/url.jpg",
	}
	for in, want := range cases {
		if got := buildImageURL(in, file, token); got != want {
			t.Errorf("buildImageURL(%q) = %q, want %q", in, got, want)
		}
	}
}
