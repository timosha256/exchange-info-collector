package models

type Announcement struct {
	ID          string `json:"-" db:"id"`
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
	URL         string `json:"url" db:"url"`
}

type BinanceAnnouncementResponse struct {
	Code          string                          `json:"code"`
	Message       *string                         `json:"message"`
	MessageDetail *string                         `json:"messageDetail"`
	Data          BinanceAnnouncementResponseData `json:"data"`
}

type BinanceAnnouncementResponseData struct {
	Catalogs []BinanceAnnouncementCatalog `json:"catalogs"`
}

type BinanceAnnouncementCatalog struct {
	Articles []Announcement `json:"articles"`
}

type BinanceAnnouncement struct {
	ID          int    `json:"id" db:"id"`
	Code        string `json:"code" db:"code"`
	Type        int    `json:"type" db:"type"`
	ReleaseDate uint   `json:"releaseDate" db:"release_date"`
}

type BybitAnnouncementResponse struct {
	RetCode    string                          `json:"ret_code"`
	RetMessage string                          `json:"ret_msg"`
	Result     BybitAnnouncementResponseResult `json:"result"`
}

type BybitAnnouncementResponseResult struct {
	Hits []Announcement `json:"hits"`
}
