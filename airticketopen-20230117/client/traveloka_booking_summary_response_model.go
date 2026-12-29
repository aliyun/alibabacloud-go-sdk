// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBookingSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaBookingSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaBookingSummaryResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaBookingSummaryResponseBody) *TravelokaBookingSummaryResponse
	GetBody() *TravelokaBookingSummaryResponseBody
}

type TravelokaBookingSummaryResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaBookingSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaBookingSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponse) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaBookingSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaBookingSummaryResponse) GetBody() *TravelokaBookingSummaryResponseBody {
	return s.Body
}

func (s *TravelokaBookingSummaryResponse) SetHeaders(v map[string]*string) *TravelokaBookingSummaryResponse {
	s.Headers = v
	return s
}

func (s *TravelokaBookingSummaryResponse) SetStatusCode(v int32) *TravelokaBookingSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaBookingSummaryResponse) SetBody(v *TravelokaBookingSummaryResponseBody) *TravelokaBookingSummaryResponse {
	s.Body = v
	return s
}

func (s *TravelokaBookingSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
