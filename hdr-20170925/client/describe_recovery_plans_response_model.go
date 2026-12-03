// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPlansResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeRecoveryPlansResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeRecoveryPlansResponse
	GetStatusCode() *int32
	SetBody(v *DescribeRecoveryPlansResponseBody) *DescribeRecoveryPlansResponse
	GetBody() *DescribeRecoveryPlansResponseBody
}

type DescribeRecoveryPlansResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeRecoveryPlansResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeRecoveryPlansResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlansResponse) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlansResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeRecoveryPlansResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeRecoveryPlansResponse) GetBody() *DescribeRecoveryPlansResponseBody {
	return s.Body
}

func (s *DescribeRecoveryPlansResponse) SetHeaders(v map[string]*string) *DescribeRecoveryPlansResponse {
	s.Headers = v
	return s
}

func (s *DescribeRecoveryPlansResponse) SetStatusCode(v int32) *DescribeRecoveryPlansResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeRecoveryPlansResponse) SetBody(v *DescribeRecoveryPlansResponseBody) *DescribeRecoveryPlansResponse {
	s.Body = v
	return s
}

func (s *DescribeRecoveryPlansResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
