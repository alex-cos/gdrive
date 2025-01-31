package main

type Resource struct {
	Kind              string                   `json:"kind"`
	ID                string                   `json:"id"`
	Name              string                   `json:"name"`
	MimeType          string                   `json:"mimeType"`
	Description       string                   `json:"description"`
	Starred           bool                     `json:"starred"`
	Trashed           bool                     `json:"trashed"`
	ExplicitlyTrashed bool                     `json:"explicitlyTrashed"`
	TrashingUser      map[string]interface{}   `json:"trashingUser"`
	TrashedTime       string                   `json:"trashedTime"`
	Parents           []string                 `json:"parents"`
	Properties        map[string]interface{}   `json:"properties"`
	AppProperties     map[string]interface{}   `json:"appProperties"`
	Spaces            []string                 `json:"spaces"`
	Version           string                   `json:"version"`
	WebContentLink    string                   `json:"webContentLink"`
	WebViewLink       string                   `json:"webViewLink"`
	IconLink          string                   `json:"iconLink"`
	HasThumbnail      bool                     `json:"hasThumbnail"`
	ThumbnailLink     string                   `json:"thumbnailLink"`
	ThumbnailVersion  string                   `json:"thumbnailVersion"`
	ViewedByMe        bool                     `json:"viewedByMe"`
	ViewedByMeTime    string                   `json:"viewedByMeTime"`
	CreatedTime       string                   `json:"createdTime"`
	ModifiedTime      string                   `json:"modifiedTime"`
	ModifiedByMe      bool                     `json:"modifiedByMe"`
	ModifiedByMeTime  string                   `json:"modifiedByMeTime"`
	Owners            []map[string]interface{} `json:"owners"`
	Shared            bool                     `json:"shared"`
	OwnedByMe         bool                     `json:"ownedByMe"`
	Capabilities      map[string]interface{}   `json:"capabilities"`
	OriginalFilename  string                   `json:"originalFilename"`
	FullFileExtension string                   `json:"fullFileExtension"`
	FileExtension     string                   `json:"fileExtension"`
	MD5Checksum       string                   `json:"md5Checksum"`
	Size              string                   `json:"size"`
	QuotaBytesUsed    string                   `json:"quotaBytesUsed"`
	IsAppAuthorized   bool                     `json:"isAppAuthorized"`
}

type ResourceList struct {
	Kind             string     `json:"kind"`
	NextPageToken    string     `json:"nextPageToken"`
	IncompleteSearch bool       `json:"incompleteSearch"`
	Files            []Resource `json:"files"`
}
