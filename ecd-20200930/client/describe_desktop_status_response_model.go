// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDesktopStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDesktopStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDesktopStatusResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDesktopStatusResponseBody) *DescribeDesktopStatusResponse
	GetBody() *DescribeDesktopStatusResponseBody
}

type DescribeDesktopStatusResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDesktopStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDesktopStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDesktopStatusResponse) GoString() string {
	return s.String()
}

func (s *DescribeDesktopStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDesktopStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDesktopStatusResponse) GetBody() *DescribeDesktopStatusResponseBody {
	return s.Body
}

func (s *DescribeDesktopStatusResponse) SetHeaders(v map[string]*string) *DescribeDesktopStatusResponse {
	s.Headers = v
	return s
}

func (s *DescribeDesktopStatusResponse) SetStatusCode(v int32) *DescribeDesktopStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDesktopStatusResponse) SetBody(v *DescribeDesktopStatusResponseBody) *DescribeDesktopStatusResponse {
	s.Body = v
	return s
}

func (s *DescribeDesktopStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
