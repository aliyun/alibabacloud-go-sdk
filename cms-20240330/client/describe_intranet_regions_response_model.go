// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntranetRegionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeIntranetRegionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeIntranetRegionsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeIntranetRegionsResponseBody) *DescribeIntranetRegionsResponse
	GetBody() *DescribeIntranetRegionsResponseBody
}

type DescribeIntranetRegionsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeIntranetRegionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeIntranetRegionsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntranetRegionsResponse) GoString() string {
	return s.String()
}

func (s *DescribeIntranetRegionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeIntranetRegionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeIntranetRegionsResponse) GetBody() *DescribeIntranetRegionsResponseBody {
	return s.Body
}

func (s *DescribeIntranetRegionsResponse) SetHeaders(v map[string]*string) *DescribeIntranetRegionsResponse {
	s.Headers = v
	return s
}

func (s *DescribeIntranetRegionsResponse) SetStatusCode(v int32) *DescribeIntranetRegionsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeIntranetRegionsResponse) SetBody(v *DescribeIntranetRegionsResponseBody) *DescribeIntranetRegionsResponse {
	s.Body = v
	return s
}

func (s *DescribeIntranetRegionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
