// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaIssueResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaIssueResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaIssueResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaIssueResponseBody) *TravelokaIssueResponse
	GetBody() *TravelokaIssueResponseBody
}

type TravelokaIssueResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaIssueResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaIssueResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponse) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaIssueResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaIssueResponse) GetBody() *TravelokaIssueResponseBody {
	return s.Body
}

func (s *TravelokaIssueResponse) SetHeaders(v map[string]*string) *TravelokaIssueResponse {
	s.Headers = v
	return s
}

func (s *TravelokaIssueResponse) SetStatusCode(v int32) *TravelokaIssueResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaIssueResponse) SetBody(v *TravelokaIssueResponseBody) *TravelokaIssueResponse {
	s.Body = v
	return s
}

func (s *TravelokaIssueResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
