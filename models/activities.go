package models

import "strings"

type ErrorResponse struct {
	Error string `json:"error"`
}

type ActivitiesResponse struct {
	Location      string           `json:"location"`
	LocationName  string           `json:"locationName"`
	FullName      string           `json:"fullName"`
	LocationSlug  string           `json:"locationSlug"`
	LocationType  string           `json:"locationType"`
	Breadcrumbs   []BreadcrumbItem `json:"breadcrumbs"`
	ActivityCount int              `json:"activityCount"`
	TotalResults  int              `json:"totalResults"`
	AverageRating float64          `json:"averageRating"`
	Activities    []Activity       `json:"activities"`
}

type BreadcrumbItem struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Activity struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Slug         string   `json:"slug"`
	Type         string   `json:"type"`
	Location     string   `json:"location"`
	Highlight    string   `json:"highlight"`
	Attribute    string   `json:"attribute"`
	TopAmenities []string `json:"topAmenities"`
	Price        float64  `json:"price"`
	ReviewScore  float64  `json:"reviewScore"`
	RatingLabel  string   `json:"ratingLabel"`
	ReviewCount  int      `json:"reviewCount"`
	Bedrooms     int      `json:"bedrooms"`
	Bathrooms    int      `json:"bathrooms"`
	Occupancy    int      `json:"occupancy"`
	FeatureImage string   `json:"featureImage"`
	BookingURL   string   `json:"bookingUrl"`
}

func NewActivitiesResponse(location string, c CategoryResponse) ActivitiesResponse {
	geo := c.GeoInfo

	name := firstNonEmpty(geo.ShortName, geo.City, geo.Name, location)

	crumbs := make([]BreadcrumbItem, 0, len(geo.Breadcrumbs))
	for _, b := range geo.Breadcrumbs {
		crumbs = append(crumbs, BreadcrumbItem{Name: b.Name, Slug: b.Slug})
	}

	activities := make([]Activity, 0, len(c.Result.Items))
	for _, it := range c.Result.Items {
		p := it.Property
		if !it.Published || strings.TrimSpace(p.PropertyName) == "" {
			continue
		}
		activities = append(activities, Activity{
			ID:           it.ID,
			Name:         strings.TrimSpace(p.PropertyName),
			Slug:         p.PropertySlug,
			Type:         p.PropertyType,
			Location:     it.GeoInfo.Display,
			Highlight:    p.PropertyHighlight,
			Attribute:    p.PropertyAttribute,
			TopAmenities: p.TopAmenities,
			Price:        p.Price,
			ReviewScore:  p.ReviewScore,
			RatingLabel:  RatingLabel(p.ReviewScore),
			ReviewCount:  p.Counts.Reviews,
			Bedrooms:     p.Counts.Bedroom,
			Bathrooms:    p.Counts.Bathroom,
			Occupancy:    p.Counts.Occupancy,
			FeatureImage: p.FeatureImage,
			BookingURL:   it.Partner.URL,
		})
	}

	return ActivitiesResponse{
		Location:      location,
		LocationName:  name,
		FullName:      firstNonEmpty(geo.Name, name),
		LocationSlug:  geo.LocationSlug,
		LocationType:  geo.LocationType,
		Breadcrumbs:   crumbs,
		ActivityCount: geo.ActivityCount,
		TotalResults:  c.Result.Count,
		AverageRating: c.Result.AverageRating,
		Activities:    activities,
	}
}

func RatingLabel(score float64) string {
	switch {
	case score >= 9:
		return "Excellent"
	case score >= 8:
		return "Very Good"
	case score >= 7:
		return "Good"
	case score > 0:
		return "Fair"
	default:
		return ""
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
