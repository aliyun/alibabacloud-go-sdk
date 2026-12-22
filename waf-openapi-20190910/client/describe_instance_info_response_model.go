// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstanceInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeInstanceInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeInstanceInfoResponse
	GetStatusCode() *int32
	SetBody(v *DescribeInstanceInfoResponseBody) *DescribeInstanceInfoResponse
	GetBody() *DescribeInstanceInfoResponseBody
}

type DescribeInstanceInfoResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeInstanceInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeInstanceInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceInfoResponse) GoString() string {
	return s.String()
}

func (s *DescribeInstanceInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeInstanceInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeInstanceInfoResponse) GetBody() *DescribeInstanceInfoResponseBody {
	return s.Body
}

func (s *DescribeInstanceInfoResponse) SetHeaders(v map[string]*string) *DescribeInstanceInfoResponse {
	s.Headers = v
	return s
}

func (s *DescribeInstanceInfoResponse) SetStatusCode(v int32) *DescribeInstanceInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeInstanceInfoResponse) SetBody(v *DescribeInstanceInfoResponseBody) *DescribeInstanceInfoResponse {
	s.Body = v
	return s
}

func (s *DescribeInstanceInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
