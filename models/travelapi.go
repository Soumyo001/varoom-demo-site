package models

type LocationResponse struct {
	Keyword string          `json:"Keyword"`
	Message string          `json:"Message"`
	GeoInfo LocationGeoInfo `json:"GeoInfo"`
}

type LocationGeoInfo struct {
	LocationID       string `json:"LocationID"`
	LocationSlug     string `json:"LocationSlug"`
	Slug             string `json:"Slug"`
	LocationType     string `json:"LocationType"`
	City             string `json:"City"`
	State            string `json:"State"`
	Country          string `json:"Country"`
	CountryCode      string `json:"CountryCode"`
	FormattedAddress string `json:"FormattedAddress"`
}

func (l LocationResponse) ResolvedSlug() string {
	if l.GeoInfo.LocationSlug != "" {
		return l.GeoInfo.LocationSlug
	}
	return l.GeoInfo.Slug
}

type CategoryResponse struct {
	Success bool            `json:"Success"`
	Message string          `json:"Message"`
	GeoInfo CategoryGeoInfo `json:"GeoInfo"`
	Result  CategoryResult  `json:"Result"`
}

type CategoryGeoInfo struct {
	Name          string       `json:"Name"`
	ShortName     string       `json:"ShortName"`
	City          string       `json:"City"`
	State         string       `json:"State"`
	Country       string       `json:"Country"`
	LocationID    string       `json:"LocationID"`
	LocationSlug  string       `json:"LocationSlug"`
	LocationType  string       `json:"LocationType"`
	ActivityCount int          `json:"ActivityCount"`
	PropertyCount int          `json:"PropertyCount"`
	Breadcrumbs   []Breadcrumb `json:"Breadcrumbs"`
}

type Breadcrumb struct {
	Name string `json:"Name"`
	Slug string `json:"Slug"`
	Type string `json:"Type"`
}

type CategoryResult struct {
	Count         int            `json:"Count"`
	AverageRating float64        `json:"AverageRating"`
	Items         []CategoryItem `json:"Items"`
}

type CategoryItem struct {
	ID        string       `json:"ID"`
	Published bool         `json:"Published"`
	GeoInfo   ItemGeoInfo  `json:"GeoInfo"`
	Property  ItemProperty `json:"Property"`
	Partner   ItemPartner  `json:"Partner"`
}

type ItemGeoInfo struct {
	City    string `json:"City"`
	Country string `json:"Country"`
	Display string `json:"Display"`
}

type ItemProperty struct {
	PropertyName      string     `json:"PropertyName"`
	PropertySlug      string     `json:"PropertySlug"`
	PropertyType      string     `json:"PropertyType"`
	PropertyAttribute string     `json:"PropertyAttribute"`
	PropertyHighlight string     `json:"PropertyHighlight"`
	FeatureImage      string     `json:"FeatureImage"`
	TopAmenities      []string   `json:"TopAmenities"`
	Price             float64    `json:"Price"`
	ReviewScore       float64    `json:"ReviewScore"`
	StarRating        float64    `json:"StarRating"`
	Counts            ItemCounts `json:"Counts"`
}

type ItemCounts struct {
	Bedroom   int `json:"Bedroom"`
	Bathroom  int `json:"Bathroom"`
	Reviews   int `json:"Reviews"`
	Occupancy int `json:"Occupancy"`
}

type ItemPartner struct {
	URL string `json:"URL"`
}
