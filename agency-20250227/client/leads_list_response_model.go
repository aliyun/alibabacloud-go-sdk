// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *LeadsListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *LeadsListResponse
	GetStatusCode() *int32
	SetBody(v *LeadsListResponseBody) *LeadsListResponse
	GetBody() *LeadsListResponseBody
}

type LeadsListResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *LeadsListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s LeadsListResponse) String() string {
	return dara.Prettify(s)
}

func (s LeadsListResponse) GoString() string {
	return s.String()
}

func (s *LeadsListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LeadsListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *LeadsListResponse) GetBody() *LeadsListResponseBody {
	return s.Body
}

func (s *LeadsListResponse) SetHeaders(v map[string]*string) *LeadsListResponse {
	s.Headers = v
	return s
}

func (s *LeadsListResponse) SetStatusCode(v int32) *LeadsListResponse {
	s.StatusCode = &v
	return s
}

func (s *LeadsListResponse) SetBody(v *LeadsListResponseBody) *LeadsListResponse {
	s.Body = v
	return s
}

func (s *LeadsListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
