// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockEventsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeWebLockEventsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeWebLockEventsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeWebLockEventsResponseBody) *DescribeWebLockEventsResponse
	GetBody() *DescribeWebLockEventsResponseBody
}

type DescribeWebLockEventsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeWebLockEventsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeWebLockEventsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockEventsResponse) GoString() string {
	return s.String()
}

func (s *DescribeWebLockEventsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeWebLockEventsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeWebLockEventsResponse) GetBody() *DescribeWebLockEventsResponseBody {
	return s.Body
}

func (s *DescribeWebLockEventsResponse) SetHeaders(v map[string]*string) *DescribeWebLockEventsResponse {
	s.Headers = v
	return s
}

func (s *DescribeWebLockEventsResponse) SetStatusCode(v int32) *DescribeWebLockEventsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeWebLockEventsResponse) SetBody(v *DescribeWebLockEventsResponseBody) *DescribeWebLockEventsResponse {
	s.Body = v
	return s
}

func (s *DescribeWebLockEventsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
