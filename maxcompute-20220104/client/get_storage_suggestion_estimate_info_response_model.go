// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionEstimateInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStorageSuggestionEstimateInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStorageSuggestionEstimateInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetStorageSuggestionEstimateInfoResponseBody) *GetStorageSuggestionEstimateInfoResponse
	GetBody() *GetStorageSuggestionEstimateInfoResponseBody
}

type GetStorageSuggestionEstimateInfoResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStorageSuggestionEstimateInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStorageSuggestionEstimateInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateInfoResponse) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStorageSuggestionEstimateInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStorageSuggestionEstimateInfoResponse) GetBody() *GetStorageSuggestionEstimateInfoResponseBody {
	return s.Body
}

func (s *GetStorageSuggestionEstimateInfoResponse) SetHeaders(v map[string]*string) *GetStorageSuggestionEstimateInfoResponse {
	s.Headers = v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponse) SetStatusCode(v int32) *GetStorageSuggestionEstimateInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponse) SetBody(v *GetStorageSuggestionEstimateInfoResponseBody) *GetStorageSuggestionEstimateInfoResponse {
	s.Body = v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
