// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSessionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSessionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSessionResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSessionResponseBody) *DescribeSessionResponse
	GetBody() *DescribeSessionResponseBody
}

type DescribeSessionResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSessionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSessionResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSessionResponse) GoString() string {
	return s.String()
}

func (s *DescribeSessionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSessionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSessionResponse) GetBody() *DescribeSessionResponseBody {
	return s.Body
}

func (s *DescribeSessionResponse) SetHeaders(v map[string]*string) *DescribeSessionResponse {
	s.Headers = v
	return s
}

func (s *DescribeSessionResponse) SetStatusCode(v int32) *DescribeSessionResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSessionResponse) SetBody(v *DescribeSessionResponseBody) *DescribeSessionResponse {
	s.Body = v
	return s
}

func (s *DescribeSessionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
