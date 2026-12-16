// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAiBomSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAiBomSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAiBomSummaryResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAiBomSummaryResponseBody) *DescribeAiBomSummaryResponse
	GetBody() *DescribeAiBomSummaryResponseBody
}

type DescribeAiBomSummaryResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAiBomSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAiBomSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAiBomSummaryResponse) GoString() string {
	return s.String()
}

func (s *DescribeAiBomSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAiBomSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAiBomSummaryResponse) GetBody() *DescribeAiBomSummaryResponseBody {
	return s.Body
}

func (s *DescribeAiBomSummaryResponse) SetHeaders(v map[string]*string) *DescribeAiBomSummaryResponse {
	s.Headers = v
	return s
}

func (s *DescribeAiBomSummaryResponse) SetStatusCode(v int32) *DescribeAiBomSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAiBomSummaryResponse) SetBody(v *DescribeAiBomSummaryResponseBody) *DescribeAiBomSummaryResponse {
	s.Body = v
	return s
}

func (s *DescribeAiBomSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
