// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *LeadsDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *LeadsDetailResponse
	GetStatusCode() *int32
	SetBody(v *LeadsDetailResponseBody) *LeadsDetailResponse
	GetBody() *LeadsDetailResponseBody
}

type LeadsDetailResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *LeadsDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s LeadsDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s LeadsDetailResponse) GoString() string {
	return s.String()
}

func (s *LeadsDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LeadsDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *LeadsDetailResponse) GetBody() *LeadsDetailResponseBody {
	return s.Body
}

func (s *LeadsDetailResponse) SetHeaders(v map[string]*string) *LeadsDetailResponse {
	s.Headers = v
	return s
}

func (s *LeadsDetailResponse) SetStatusCode(v int32) *LeadsDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *LeadsDetailResponse) SetBody(v *LeadsDetailResponseBody) *LeadsDetailResponse {
	s.Body = v
	return s
}

func (s *LeadsDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
