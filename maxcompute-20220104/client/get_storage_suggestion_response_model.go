// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStorageSuggestionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStorageSuggestionResponse
	GetStatusCode() *int32
	SetBody(v *GetStorageSuggestionResponseBody) *GetStorageSuggestionResponse
	GetBody() *GetStorageSuggestionResponseBody
}

type GetStorageSuggestionResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStorageSuggestionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStorageSuggestionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionResponse) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStorageSuggestionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStorageSuggestionResponse) GetBody() *GetStorageSuggestionResponseBody {
	return s.Body
}

func (s *GetStorageSuggestionResponse) SetHeaders(v map[string]*string) *GetStorageSuggestionResponse {
	s.Headers = v
	return s
}

func (s *GetStorageSuggestionResponse) SetStatusCode(v int32) *GetStorageSuggestionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStorageSuggestionResponse) SetBody(v *GetStorageSuggestionResponseBody) *GetStorageSuggestionResponse {
	s.Body = v
	return s
}

func (s *GetStorageSuggestionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
