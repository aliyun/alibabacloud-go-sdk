// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionDownloadUrlResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStorageSuggestionDownloadUrlResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStorageSuggestionDownloadUrlResponse
	GetStatusCode() *int32
	SetBody(v *GetStorageSuggestionDownloadUrlResponseBody) *GetStorageSuggestionDownloadUrlResponse
	GetBody() *GetStorageSuggestionDownloadUrlResponseBody
}

type GetStorageSuggestionDownloadUrlResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStorageSuggestionDownloadUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStorageSuggestionDownloadUrlResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionDownloadUrlResponse) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionDownloadUrlResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStorageSuggestionDownloadUrlResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStorageSuggestionDownloadUrlResponse) GetBody() *GetStorageSuggestionDownloadUrlResponseBody {
	return s.Body
}

func (s *GetStorageSuggestionDownloadUrlResponse) SetHeaders(v map[string]*string) *GetStorageSuggestionDownloadUrlResponse {
	s.Headers = v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponse) SetStatusCode(v int32) *GetStorageSuggestionDownloadUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponse) SetBody(v *GetStorageSuggestionDownloadUrlResponseBody) *GetStorageSuggestionDownloadUrlResponse {
	s.Body = v
	return s
}

func (s *GetStorageSuggestionDownloadUrlResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
