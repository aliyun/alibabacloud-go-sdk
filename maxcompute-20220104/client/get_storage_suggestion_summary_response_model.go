// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStorageSuggestionSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStorageSuggestionSummaryResponse
	GetStatusCode() *int32
	SetBody(v *GetStorageSuggestionSummaryResponseBody) *GetStorageSuggestionSummaryResponse
	GetBody() *GetStorageSuggestionSummaryResponseBody
}

type GetStorageSuggestionSummaryResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStorageSuggestionSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStorageSuggestionSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryResponse) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStorageSuggestionSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStorageSuggestionSummaryResponse) GetBody() *GetStorageSuggestionSummaryResponseBody {
	return s.Body
}

func (s *GetStorageSuggestionSummaryResponse) SetHeaders(v map[string]*string) *GetStorageSuggestionSummaryResponse {
	s.Headers = v
	return s
}

func (s *GetStorageSuggestionSummaryResponse) SetStatusCode(v int32) *GetStorageSuggestionSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponse) SetBody(v *GetStorageSuggestionSummaryResponseBody) *GetStorageSuggestionSummaryResponse {
	s.Body = v
	return s
}

func (s *GetStorageSuggestionSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
