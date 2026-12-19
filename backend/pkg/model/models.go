package model

import "time"

type DayOperatingHours struct {
	Open   string `json:"open"`
	Close  string `json:"close"`
	Closed bool   `json:"closed"`
}

type OperatingHours struct {
	Mon DayOperatingHours `json:"mon"`
	Tue DayOperatingHours `json:"tue"`
	Wed DayOperatingHours `json:"wed"`
	Thu DayOperatingHours `json:"thu"`
	Fri DayOperatingHours `json:"fri"`
	Sat DayOperatingHours `json:"sat"`
	Sun DayOperatingHours `json:"sun"`
}

func DefaultOperatingHours() OperatingHours {
	weekday := DayOperatingHours{Open: "08:00", Close: "22:00", Closed: false}
	weekend := DayOperatingHours{Open: "08:00", Close: "23:00", Closed: false}
	return OperatingHours{
		Mon: weekday,
		Tue: weekday,
		Wed: weekday,
		Thu: weekday,
		Fri: weekend,
		Sat: weekend,
		Sun: weekday,
	}
}

type CafeProfile struct {
	ID                string         `json:"id"`
	Slug              string         `json:"slug"`
	Name              string         `json:"name"`
	Description       string         `json:"description"`
	LogoURL           string         `json:"logo_url"`
	WhatsappNumber    string         `json:"whatsapp_number"`
	InstagramURL      string         `json:"instagram_url"`
	GoogleMapsURL     string         `json:"google_maps_url"`
	GoogleReviewURL   string         `json:"google_review_url"`
	GoogleRating      float64        `json:"google_rating"`
	GoogleReviewCount int            `json:"google_review_count"`
	Timezone          string         `json:"timezone"`
	IsForceClosed     bool           `json:"is_force_closed"`
	IsOpenNow         *bool          `json:"is_open_now,omitempty"`
	TodayHours        string         `json:"today_hours,omitempty"`
	OperatingHours    OperatingHours `json:"operating_hours"`
	PromoActive       bool           `json:"promo_active"`
	PromoTitle        string         `json:"promo_title"`
	PromoDescription  string         `json:"promo_description"`
	PromoImageURL     string         `json:"promo_image_url"`
	WifiSSID          string         `json:"wifi_ssid"`
	WifiPassword      string         `json:"wifi_password"`
	MenuVersion       int64          `json:"menu_version"`
}

type CafeAuthRecord struct {
	Cafe         CafeProfile
	OwnerEmail   string
	PasswordHash string
	IsActive     bool
}

type Category struct {
	ID        string `json:"id"`
	CafeID    string `json:"cafe_id,omitempty"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	SortOrder int    `json:"sort_order"`
	IsActive  *bool  `json:"is_active,omitempty"`
}

type MenuItem struct {
	ID           string  `json:"id"`
	CafeID       string  `json:"cafe_id,omitempty"`
	CategoryID   *string `json:"category_id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        int     `json:"price"`
	ImageURL     string  `json:"image_url"`
	IsBestSeller bool    `json:"is_best_seller"`
	IsSoldOut    bool    `json:"is_sold_out"`
	IsAvailable  *bool   `json:"is_available,omitempty"`
	SortOrder    int     `json:"sort_order"`
}

type PublicCafeResponse struct {
	Cafe       CafeProfile `json:"cafe"`
	Categories []Category  `json:"categories"`
	MenuItems  []MenuItem  `json:"menu_items"`
}

type InternalReview struct {
	ID              string    `json:"id"`
	CafeID          string    `json:"cafe_id"`
	Rating          int       `json:"rating"`
	Comment         string    `json:"comment"`
	CustomerName    string    `json:"customer_name,omitempty"`
	CustomerContact string    `json:"customer_contact,omitempty"`
	IsResolved      bool      `json:"is_resolved"`
	CreatedAt       time.Time `json:"created_at"`
}

type AnalyticsSummary struct {
	Days            int `json:"days"`
	PageViews       int `json:"page_views"`
	GmapsClicks     int `json:"gmaps_clicks"`
	ReviewRedirects int `json:"review_redirects"`
	InternalReviews int `json:"internal_reviews"`
}
