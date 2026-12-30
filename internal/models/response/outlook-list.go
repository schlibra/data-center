package response

type OutlookListUpdateResponse struct {
	ID     string                  `json:"id"`
	Fields OutlookListRecordFields `json:"fields"`
}
type OutlookListRecordFields struct {
	ID       int    `json:"ID"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Username struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"username"`
	Totp         string `json:"totp"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
type OutlookListRecord struct {
	AuthNumber       int                     `json:"authNumber"`
	CreatedBy        string                  `json:"createdBy"`
	CreatedTime      string                  `json:"createdTime"`
	Fields           OutlookListRecordFields `json:"fields"`
	ID               string                  `json:"id"`
	LastModifiedBy   string                  `json:"lastModifiedBy"`
	LastModifiedTime string                  `json:"lastModifiedTime"`
	Name             string                  `json:"name"`
}

type OutlookList struct {
	Extra struct {
		NextCursor string `json:"nextCursor"`
	} `json:"extra"`
	Records []OutlookListRecord `json:"records"`
}
type OutlookListResponse struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Code    string `json:"code"`
}
