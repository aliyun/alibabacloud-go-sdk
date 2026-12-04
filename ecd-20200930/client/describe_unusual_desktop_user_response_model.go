// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUnusualDesktopUserResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeUnusualDesktopUserResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeUnusualDesktopUserResponse
	GetStatusCode() *int32
	SetBody(v *DescribeUnusualDesktopUserResponseBody) *DescribeUnusualDesktopUserResponse
	GetBody() *DescribeUnusualDesktopUserResponseBody
}

type DescribeUnusualDesktopUserResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeUnusualDesktopUserResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeUnusualDesktopUserResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeUnusualDesktopUserResponse) GoString() string {
	return s.String()
}

func (s *DescribeUnusualDesktopUserResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeUnusualDesktopUserResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeUnusualDesktopUserResponse) GetBody() *DescribeUnusualDesktopUserResponseBody {
	return s.Body
}

func (s *DescribeUnusualDesktopUserResponse) SetHeaders(v map[string]*string) *DescribeUnusualDesktopUserResponse {
	s.Headers = v
	return s
}

func (s *DescribeUnusualDesktopUserResponse) SetStatusCode(v int32) *DescribeUnusualDesktopUserResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponse) SetBody(v *DescribeUnusualDesktopUserResponseBody) *DescribeUnusualDesktopUserResponse {
	s.Body = v
	return s
}

func (s *DescribeUnusualDesktopUserResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
