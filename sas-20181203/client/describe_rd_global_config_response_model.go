// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRdGlobalConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeRdGlobalConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeRdGlobalConfigResponse
	GetStatusCode() *int32
	SetBody(v *DescribeRdGlobalConfigResponseBody) *DescribeRdGlobalConfigResponse
	GetBody() *DescribeRdGlobalConfigResponseBody
}

type DescribeRdGlobalConfigResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeRdGlobalConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeRdGlobalConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeRdGlobalConfigResponse) GoString() string {
	return s.String()
}

func (s *DescribeRdGlobalConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeRdGlobalConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeRdGlobalConfigResponse) GetBody() *DescribeRdGlobalConfigResponseBody {
	return s.Body
}

func (s *DescribeRdGlobalConfigResponse) SetHeaders(v map[string]*string) *DescribeRdGlobalConfigResponse {
	s.Headers = v
	return s
}

func (s *DescribeRdGlobalConfigResponse) SetStatusCode(v int32) *DescribeRdGlobalConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeRdGlobalConfigResponse) SetBody(v *DescribeRdGlobalConfigResponseBody) *DescribeRdGlobalConfigResponse {
	s.Body = v
	return s
}

func (s *DescribeRdGlobalConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
