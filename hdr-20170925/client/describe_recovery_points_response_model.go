// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPointsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeRecoveryPointsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeRecoveryPointsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeRecoveryPointsResponseBody) *DescribeRecoveryPointsResponse
	GetBody() *DescribeRecoveryPointsResponseBody
}

type DescribeRecoveryPointsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeRecoveryPointsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeRecoveryPointsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPointsResponse) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPointsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeRecoveryPointsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeRecoveryPointsResponse) GetBody() *DescribeRecoveryPointsResponseBody {
	return s.Body
}

func (s *DescribeRecoveryPointsResponse) SetHeaders(v map[string]*string) *DescribeRecoveryPointsResponse {
	s.Headers = v
	return s
}

func (s *DescribeRecoveryPointsResponse) SetStatusCode(v int32) *DescribeRecoveryPointsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeRecoveryPointsResponse) SetBody(v *DescribeRecoveryPointsResponseBody) *DescribeRecoveryPointsResponse {
	s.Body = v
	return s
}

func (s *DescribeRecoveryPointsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
