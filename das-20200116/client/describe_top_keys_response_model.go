// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTopKeysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeTopKeysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeTopKeysResponse
	GetStatusCode() *int32
	SetBody(v *DescribeTopKeysResponseBody) *DescribeTopKeysResponse
	GetBody() *DescribeTopKeysResponseBody
}

type DescribeTopKeysResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeTopKeysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeTopKeysResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeTopKeysResponse) GoString() string {
	return s.String()
}

func (s *DescribeTopKeysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeTopKeysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeTopKeysResponse) GetBody() *DescribeTopKeysResponseBody {
	return s.Body
}

func (s *DescribeTopKeysResponse) SetHeaders(v map[string]*string) *DescribeTopKeysResponse {
	s.Headers = v
	return s
}

func (s *DescribeTopKeysResponse) SetStatusCode(v int32) *DescribeTopKeysResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeTopKeysResponse) SetBody(v *DescribeTopKeysResponseBody) *DescribeTopKeysResponse {
	s.Body = v
	return s
}

func (s *DescribeTopKeysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
