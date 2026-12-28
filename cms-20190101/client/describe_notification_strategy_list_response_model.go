// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNotificationStrategyListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeNotificationStrategyListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeNotificationStrategyListResponse
	GetStatusCode() *int32
	SetBody(v *DescribeNotificationStrategyListResponseBody) *DescribeNotificationStrategyListResponse
	GetBody() *DescribeNotificationStrategyListResponseBody
}

type DescribeNotificationStrategyListResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeNotificationStrategyListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeNotificationStrategyListResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationStrategyListResponse) GoString() string {
	return s.String()
}

func (s *DescribeNotificationStrategyListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeNotificationStrategyListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeNotificationStrategyListResponse) GetBody() *DescribeNotificationStrategyListResponseBody {
	return s.Body
}

func (s *DescribeNotificationStrategyListResponse) SetHeaders(v map[string]*string) *DescribeNotificationStrategyListResponse {
	s.Headers = v
	return s
}

func (s *DescribeNotificationStrategyListResponse) SetStatusCode(v int32) *DescribeNotificationStrategyListResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeNotificationStrategyListResponse) SetBody(v *DescribeNotificationStrategyListResponseBody) *DescribeNotificationStrategyListResponse {
	s.Body = v
	return s
}

func (s *DescribeNotificationStrategyListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
