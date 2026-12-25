// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAccountConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAccountConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAccountConfigResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAccountConfigResponseBody) *DescribeAccountConfigResponse
	GetBody() *DescribeAccountConfigResponseBody
}

type DescribeAccountConfigResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAccountConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAccountConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAccountConfigResponse) GoString() string {
	return s.String()
}

func (s *DescribeAccountConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAccountConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAccountConfigResponse) GetBody() *DescribeAccountConfigResponseBody {
	return s.Body
}

func (s *DescribeAccountConfigResponse) SetHeaders(v map[string]*string) *DescribeAccountConfigResponse {
	s.Headers = v
	return s
}

func (s *DescribeAccountConfigResponse) SetStatusCode(v int32) *DescribeAccountConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAccountConfigResponse) SetBody(v *DescribeAccountConfigResponseBody) *DescribeAccountConfigResponse {
	s.Body = v
	return s
}

func (s *DescribeAccountConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
