// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAutoFixConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAutoFixConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAutoFixConfigResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAutoFixConfigResponseBody) *DescribeAutoFixConfigResponse
	GetBody() *DescribeAutoFixConfigResponseBody
}

type DescribeAutoFixConfigResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAutoFixConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAutoFixConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAutoFixConfigResponse) GoString() string {
	return s.String()
}

func (s *DescribeAutoFixConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAutoFixConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAutoFixConfigResponse) GetBody() *DescribeAutoFixConfigResponseBody {
	return s.Body
}

func (s *DescribeAutoFixConfigResponse) SetHeaders(v map[string]*string) *DescribeAutoFixConfigResponse {
	s.Headers = v
	return s
}

func (s *DescribeAutoFixConfigResponse) SetStatusCode(v int32) *DescribeAutoFixConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAutoFixConfigResponse) SetBody(v *DescribeAutoFixConfigResponseBody) *DescribeAutoFixConfigResponse {
	s.Body = v
	return s
}

func (s *DescribeAutoFixConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
