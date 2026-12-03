// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeThirdAppsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeThirdAppsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeThirdAppsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeThirdAppsResponseBody) *DescribeThirdAppsResponse
	GetBody() *DescribeThirdAppsResponseBody
}

type DescribeThirdAppsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeThirdAppsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeThirdAppsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeThirdAppsResponse) GoString() string {
	return s.String()
}

func (s *DescribeThirdAppsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeThirdAppsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeThirdAppsResponse) GetBody() *DescribeThirdAppsResponseBody {
	return s.Body
}

func (s *DescribeThirdAppsResponse) SetHeaders(v map[string]*string) *DescribeThirdAppsResponse {
	s.Headers = v
	return s
}

func (s *DescribeThirdAppsResponse) SetStatusCode(v int32) *DescribeThirdAppsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeThirdAppsResponse) SetBody(v *DescribeThirdAppsResponseBody) *DescribeThirdAppsResponse {
	s.Body = v
	return s
}

func (s *DescribeThirdAppsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
