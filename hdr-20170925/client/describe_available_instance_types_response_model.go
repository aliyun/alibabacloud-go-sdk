// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAvailableInstanceTypesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAvailableInstanceTypesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAvailableInstanceTypesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAvailableInstanceTypesResponseBody) *DescribeAvailableInstanceTypesResponse
	GetBody() *DescribeAvailableInstanceTypesResponseBody
}

type DescribeAvailableInstanceTypesResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAvailableInstanceTypesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAvailableInstanceTypesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableInstanceTypesResponse) GoString() string {
	return s.String()
}

func (s *DescribeAvailableInstanceTypesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAvailableInstanceTypesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAvailableInstanceTypesResponse) GetBody() *DescribeAvailableInstanceTypesResponseBody {
	return s.Body
}

func (s *DescribeAvailableInstanceTypesResponse) SetHeaders(v map[string]*string) *DescribeAvailableInstanceTypesResponse {
	s.Headers = v
	return s
}

func (s *DescribeAvailableInstanceTypesResponse) SetStatusCode(v int32) *DescribeAvailableInstanceTypesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponse) SetBody(v *DescribeAvailableInstanceTypesResponseBody) *DescribeAvailableInstanceTypesResponse {
	s.Body = v
	return s
}

func (s *DescribeAvailableInstanceTypesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
