// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionEntitiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeProtectionEntitiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeProtectionEntitiesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeProtectionEntitiesResponseBody) *DescribeProtectionEntitiesResponse
	GetBody() *DescribeProtectionEntitiesResponseBody
}

type DescribeProtectionEntitiesResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeProtectionEntitiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeProtectionEntitiesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponse) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeProtectionEntitiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeProtectionEntitiesResponse) GetBody() *DescribeProtectionEntitiesResponseBody {
	return s.Body
}

func (s *DescribeProtectionEntitiesResponse) SetHeaders(v map[string]*string) *DescribeProtectionEntitiesResponse {
	s.Headers = v
	return s
}

func (s *DescribeProtectionEntitiesResponse) SetStatusCode(v int32) *DescribeProtectionEntitiesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeProtectionEntitiesResponse) SetBody(v *DescribeProtectionEntitiesResponseBody) *DescribeProtectionEntitiesResponse {
	s.Body = v
	return s
}

func (s *DescribeProtectionEntitiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
