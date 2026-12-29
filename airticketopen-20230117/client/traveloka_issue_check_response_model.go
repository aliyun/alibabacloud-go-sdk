// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaIssueCheckResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaIssueCheckResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaIssueCheckResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaIssueCheckResponseBody) *TravelokaIssueCheckResponse
	GetBody() *TravelokaIssueCheckResponseBody
}

type TravelokaIssueCheckResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaIssueCheckResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaIssueCheckResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueCheckResponse) GoString() string {
	return s.String()
}

func (s *TravelokaIssueCheckResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaIssueCheckResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaIssueCheckResponse) GetBody() *TravelokaIssueCheckResponseBody {
	return s.Body
}

func (s *TravelokaIssueCheckResponse) SetHeaders(v map[string]*string) *TravelokaIssueCheckResponse {
	s.Headers = v
	return s
}

func (s *TravelokaIssueCheckResponse) SetStatusCode(v int32) *TravelokaIssueCheckResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaIssueCheckResponse) SetBody(v *TravelokaIssueCheckResponseBody) *TravelokaIssueCheckResponse {
	s.Body = v
	return s
}

func (s *TravelokaIssueCheckResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
