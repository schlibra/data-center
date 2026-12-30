package response

import "time"

type outlookMessageValueBody struct {
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

type outlookMessageValueEmailAddress struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type outlookMessageValueSender struct {
	EmailAddress outlookMessageValueEmailAddress `json:"emailAddress"`
}

type outlookMessageValueFrom struct {
	EmailAddress outlookMessageValueEmailAddress `json:"emailAddress"`
}

type outlookMessageValueToRecipients struct {
	EmailAddress outlookMessageValueEmailAddress `json:"emailAddress"`
}

type outlookMessageValueFlag struct {
	FlagStatus string `json:"flagStatus"`
}

type OutlookMessageValue struct {
	ETag                       string                            `json:"@odata.etag"`
	ID                         string                            `json:"id"`
	CreatedDateTime            time.Time                         `json:"createdDateTime"`
	LastModifiedDateTime       time.Time                         `json:"lastModifiedDateTime"`
	ChangeKey                  string                            `json:"changeKey"`
	Categories                 []any                             `json:"categories"`
	ReceivedDateTime           time.Time                         `json:"receivedDateTime"`
	SentDateTime               time.Time                         `json:"sentDateTime"`
	HasAttachments             bool                              `json:"hasAttachments"`
	InternetMessageId          string                            `json:"internetMessageId"`
	Subject                    string                            `json:"subject"`
	BodyPreview                string                            `json:"bodyPreview"`
	Importance                 string                            `json:"importance"`
	ParentFolderId             string                            `json:"parentFolderId"`
	ConversationIndex          string                            `json:"conversationIndex"`
	IsDeliveryReceiptRequested bool                              `json:"isDeliveryReceiptRequested"`
	IsReadReceiptRequested     bool                              `json:"isReadReceiptRequested"`
	IsRead                     bool                              `json:"isRead"`
	IsDraft                    bool                              `json:"isDraft"`
	WebLink                    string                            `json:"webLink"`
	InferenceClassification    string                            `json:"inferenceClassification"`
	Body                       outlookMessageValueBody           `json:"body"`
	Sender                     outlookMessageValueSender         `json:"sender"`
	From                       outlookMessageValueFrom           `json:"from"`
	ToRecipients               []outlookMessageValueToRecipients `json:"toRecipients"`
	CcRecipients               []any                             `json:"ccRecipients"`
	BccRecipients              []any                             `json:"bccRecipients"`
	ReplyTo                    []any                             `json:"replyTo"`
	Flag                       outlookMessageValueFlag           `json:"flag"`
}

type OutlookMessage struct {
	Context  string                `json:"@odata.context"`
	Value    []OutlookMessageValue `json:"value"`
	NextLink string                `json:"@odata.nextLink"`
}
