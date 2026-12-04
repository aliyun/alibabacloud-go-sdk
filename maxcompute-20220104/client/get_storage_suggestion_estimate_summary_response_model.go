// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionEstimateSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStorageSuggestionEstimateSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStorageSuggestionEstimateSummaryResponse
	GetStatusCode() *int32
	SetBody(v *GetStorageSuggestionEstimateSummaryResponseBody) *GetStorageSuggestionEstimateSummaryResponse
	GetBody() *GetStorageSuggestionEstimateSummaryResponseBody
}

type GetStorageSuggestionEstimateSummaryResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStorageSuggestionEstimateSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStorageSuggestionEstimateSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateSummaryResponse) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStorageSuggestionEstimateSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStorageSuggestionEstimateSummaryResponse) GetBody() *GetStorageSuggestionEstimateSummaryResponseBody {
	return s.Body
}

func (s *GetStorageSuggestionEstimateSummaryResponse) SetHeaders(v map[string]*string) *GetStorageSuggestionEstimateSummaryResponse {
	s.Headers = v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponse) SetStatusCode(v int32) *GetStorageSuggestionEstimateSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponse) SetBody(v *GetStorageSuggestionEstimateSummaryResponseBody) *GetStorageSuggestionEstimateSummaryResponse {
	s.Body = v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
