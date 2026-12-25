// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayCategoriesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayCategoriesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayCategoriesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayCategoriesResponseBody) *DescribeGatewayCategoriesResponse
	GetBody() *DescribeGatewayCategoriesResponseBody
}

type DescribeGatewayCategoriesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayCategoriesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayCategoriesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCategoriesResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCategoriesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayCategoriesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayCategoriesResponse) GetBody() *DescribeGatewayCategoriesResponseBody {
	return s.Body
}

func (s *DescribeGatewayCategoriesResponse) SetHeaders(v map[string]*string) *DescribeGatewayCategoriesResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayCategoriesResponse) SetStatusCode(v int32) *DescribeGatewayCategoriesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayCategoriesResponse) SetBody(v *DescribeGatewayCategoriesResponseBody) *DescribeGatewayCategoriesResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayCategoriesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
