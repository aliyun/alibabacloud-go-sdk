// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMonitorAccountInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeMonitorAccountInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeMonitorAccountInfoResponse
	GetStatusCode() *int32
	SetBody(v *DescribeMonitorAccountInfoResponseBody) *DescribeMonitorAccountInfoResponse
	GetBody() *DescribeMonitorAccountInfoResponseBody
}

type DescribeMonitorAccountInfoResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeMonitorAccountInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeMonitorAccountInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeMonitorAccountInfoResponse) GoString() string {
	return s.String()
}

func (s *DescribeMonitorAccountInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeMonitorAccountInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeMonitorAccountInfoResponse) GetBody() *DescribeMonitorAccountInfoResponseBody {
	return s.Body
}

func (s *DescribeMonitorAccountInfoResponse) SetHeaders(v map[string]*string) *DescribeMonitorAccountInfoResponse {
	s.Headers = v
	return s
}

func (s *DescribeMonitorAccountInfoResponse) SetStatusCode(v int32) *DescribeMonitorAccountInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeMonitorAccountInfoResponse) SetBody(v *DescribeMonitorAccountInfoResponseBody) *DescribeMonitorAccountInfoResponse {
	s.Body = v
	return s
}

func (s *DescribeMonitorAccountInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
