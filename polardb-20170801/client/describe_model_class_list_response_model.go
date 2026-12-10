// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeModelClassListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeModelClassListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeModelClassListResponse
	GetStatusCode() *int32
	SetBody(v *DescribeModelClassListResponseBody) *DescribeModelClassListResponse
	GetBody() *DescribeModelClassListResponseBody
}

type DescribeModelClassListResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeModelClassListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeModelClassListResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeModelClassListResponse) GoString() string {
	return s.String()
}

func (s *DescribeModelClassListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeModelClassListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeModelClassListResponse) GetBody() *DescribeModelClassListResponseBody {
	return s.Body
}

func (s *DescribeModelClassListResponse) SetHeaders(v map[string]*string) *DescribeModelClassListResponse {
	s.Headers = v
	return s
}

func (s *DescribeModelClassListResponse) SetStatusCode(v int32) *DescribeModelClassListResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeModelClassListResponse) SetBody(v *DescribeModelClassListResponseBody) *DescribeModelClassListResponse {
	s.Body = v
	return s
}

func (s *DescribeModelClassListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
