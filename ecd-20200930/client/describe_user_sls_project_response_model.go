// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserSlsProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeUserSlsProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeUserSlsProjectResponse
	GetStatusCode() *int32
	SetBody(v *DescribeUserSlsProjectResponseBody) *DescribeUserSlsProjectResponse
	GetBody() *DescribeUserSlsProjectResponseBody
}

type DescribeUserSlsProjectResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeUserSlsProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeUserSlsProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserSlsProjectResponse) GoString() string {
	return s.String()
}

func (s *DescribeUserSlsProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeUserSlsProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeUserSlsProjectResponse) GetBody() *DescribeUserSlsProjectResponseBody {
	return s.Body
}

func (s *DescribeUserSlsProjectResponse) SetHeaders(v map[string]*string) *DescribeUserSlsProjectResponse {
	s.Headers = v
	return s
}

func (s *DescribeUserSlsProjectResponse) SetStatusCode(v int32) *DescribeUserSlsProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeUserSlsProjectResponse) SetBody(v *DescribeUserSlsProjectResponseBody) *DescribeUserSlsProjectResponse {
	s.Body = v
	return s
}

func (s *DescribeUserSlsProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
