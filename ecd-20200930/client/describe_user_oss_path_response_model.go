// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserOssPathResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeUserOssPathResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeUserOssPathResponse
	GetStatusCode() *int32
	SetBody(v *DescribeUserOssPathResponseBody) *DescribeUserOssPathResponse
	GetBody() *DescribeUserOssPathResponseBody
}

type DescribeUserOssPathResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeUserOssPathResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeUserOssPathResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserOssPathResponse) GoString() string {
	return s.String()
}

func (s *DescribeUserOssPathResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeUserOssPathResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeUserOssPathResponse) GetBody() *DescribeUserOssPathResponseBody {
	return s.Body
}

func (s *DescribeUserOssPathResponse) SetHeaders(v map[string]*string) *DescribeUserOssPathResponse {
	s.Headers = v
	return s
}

func (s *DescribeUserOssPathResponse) SetStatusCode(v int32) *DescribeUserOssPathResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeUserOssPathResponse) SetBody(v *DescribeUserOssPathResponseBody) *DescribeUserOssPathResponse {
	s.Body = v
	return s
}

func (s *DescribeUserOssPathResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
