package uploads

type Empty struct {
}

type FunctionUploadRequest struct {
	FileName                string `json:"fileName"`
	SignedUrlTimeoutSeconds *int   `json:"signedUrlTimeoutSeconds,omitempty"`
}

type FunctionUploadResponse struct {
	Headers                 map[string]string `json:"headers,omitempty"`
	SignedUrlTimeoutSeconds *int              `json:"signedUrlTimeoutSeconds,omitempty"`
	Url                     *string           `json:"url,omitempty"`
}

type LearningCoverArtUploadUrlRequest struct {
	ContentMd5              *string `json:"contentMd5,omitempty"`
	ContentType             string  `json:"contentType"`
	FileName                *string `json:"fileName,omitempty"`
	ServerSideEncryption    *string `json:"serverSideEncryption,omitempty"`
	SignedUrlTimeoutSeconds *int    `json:"signedUrlTimeoutSeconds,omitempty"`
}

type UploadUrlRequest struct {
	ContentMd5              *string `json:"contentMd5,omitempty"`
	ContentType             *string `json:"contentType,omitempty"`
	FileName                *string `json:"fileName,omitempty"`
	ServerSideEncryption    *string `json:"serverSideEncryption,omitempty"`
	SignedUrlTimeoutSeconds *int    `json:"signedUrlTimeoutSeconds,omitempty"`
}

type UploadUrlResponse struct {
	Headers   map[string]string `json:"headers,omitempty"`
	UploadKey *string           `json:"uploadKey,omitempty"`
	Url       *string           `json:"url,omitempty"`
}
