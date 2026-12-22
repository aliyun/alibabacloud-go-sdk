// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLogServiceStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeLogServiceStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeLogServiceStatusResponse
	GetStatusCode() *int32
	SetBody(v *DescribeLogServiceStatusResponseBody) *DescribeLogServiceStatusResponse
	GetBody() *DescribeLogServiceStatusResponseBody
}

type DescribeLogServiceStatusResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeLogServiceStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeLogServiceStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogServiceStatusResponse) GoString() string {
	return s.String()
}

func (s *DescribeLogServiceStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeLogServiceStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeLogServiceStatusResponse) GetBody() *DescribeLogServiceStatusResponseBody {
	return s.Body
}

func (s *DescribeLogServiceStatusResponse) SetHeaders(v map[string]*string) *DescribeLogServiceStatusResponse {
	s.Headers = v
	return s
}

func (s *DescribeLogServiceStatusResponse) SetStatusCode(v int32) *DescribeLogServiceStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeLogServiceStatusResponse) SetBody(v *DescribeLogServiceStatusResponseBody) *DescribeLogServiceStatusResponse {
	s.Body = v
	return s
}

func (s *DescribeLogServiceStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
