// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProductMetaResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeProductMetaResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeProductMetaResponse
	GetStatusCode() *int32
	SetBody(v *DescribeProductMetaResponseBody) *DescribeProductMetaResponse
	GetBody() *DescribeProductMetaResponseBody
}

type DescribeProductMetaResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeProductMetaResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeProductMetaResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponse) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeProductMetaResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeProductMetaResponse) GetBody() *DescribeProductMetaResponseBody {
	return s.Body
}

func (s *DescribeProductMetaResponse) SetHeaders(v map[string]*string) *DescribeProductMetaResponse {
	s.Headers = v
	return s
}

func (s *DescribeProductMetaResponse) SetStatusCode(v int32) *DescribeProductMetaResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeProductMetaResponse) SetBody(v *DescribeProductMetaResponseBody) *DescribeProductMetaResponse {
	s.Body = v
	return s
}

func (s *DescribeProductMetaResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
