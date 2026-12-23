// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeApiListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeApiListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeApiListResponse
	GetStatusCode() *int32
	SetBody(v *DescribeApiListResponseBody) *DescribeApiListResponse
	GetBody() *DescribeApiListResponseBody
}

type DescribeApiListResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeApiListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeApiListResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeApiListResponse) GoString() string {
	return s.String()
}

func (s *DescribeApiListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeApiListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeApiListResponse) GetBody() *DescribeApiListResponseBody {
	return s.Body
}

func (s *DescribeApiListResponse) SetHeaders(v map[string]*string) *DescribeApiListResponse {
	s.Headers = v
	return s
}

func (s *DescribeApiListResponse) SetStatusCode(v int32) *DescribeApiListResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeApiListResponse) SetBody(v *DescribeApiListResponseBody) *DescribeApiListResponse {
	s.Body = v
	return s
}

func (s *DescribeApiListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
