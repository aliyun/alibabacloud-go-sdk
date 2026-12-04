// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionDownloadUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *GetStorageSuggestionDownloadUrlResponseBody
	GetData() *string
	SetErrorCode(v string) *GetStorageSuggestionDownloadUrlResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetStorageSuggestionDownloadUrlResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetStorageSuggestionDownloadUrlResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetStorageSuggestionDownloadUrlResponseBody
	GetRequestId() *string
}

type GetStorageSuggestionDownloadUrlResponseBody struct {
	// The signed OSS download URL that is valid for 10 minutes, returned when the file is ready. If the file is still being prepared, the message "Storage cost data is being prepared. Please wait." is returned. Retry later with the original parameters.
	//
	// example:
	//
	// https://example.com/storage/suggestion.csv
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetStorageSuggestionDownloadUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionDownloadUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) GetData() *string {
	return s.Data
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) SetData(v string) *GetStorageSuggestionDownloadUrlResponseBody {
	s.Data = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) SetErrorCode(v string) *GetStorageSuggestionDownloadUrlResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) SetErrorMsg(v string) *GetStorageSuggestionDownloadUrlResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) SetHttpCode(v int32) *GetStorageSuggestionDownloadUrlResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) SetRequestId(v string) *GetStorageSuggestionDownloadUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponseBody) Validate() error {
	return dara.Validate(s)
}
