// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeServersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeServersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeServersResponse
	GetStatusCode() *int32
	SetBody(v *DescribeServersResponseBody) *DescribeServersResponse
	GetBody() *DescribeServersResponseBody
}

type DescribeServersResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeServersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeServersResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeServersResponse) GoString() string {
	return s.String()
}

func (s *DescribeServersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeServersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeServersResponse) GetBody() *DescribeServersResponseBody {
	return s.Body
}

func (s *DescribeServersResponse) SetHeaders(v map[string]*string) *DescribeServersResponse {
	s.Headers = v
	return s
}

func (s *DescribeServersResponse) SetStatusCode(v int32) *DescribeServersResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeServersResponse) SetBody(v *DescribeServersResponseBody) *DescribeServersResponse {
	s.Body = v
	return s
}

func (s *DescribeServersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
