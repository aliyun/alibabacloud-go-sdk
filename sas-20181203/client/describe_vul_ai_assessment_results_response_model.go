// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulAiAssessmentResultsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeVulAiAssessmentResultsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeVulAiAssessmentResultsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeVulAiAssessmentResultsResponseBody) *DescribeVulAiAssessmentResultsResponse
	GetBody() *DescribeVulAiAssessmentResultsResponseBody
}

type DescribeVulAiAssessmentResultsResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeVulAiAssessmentResultsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeVulAiAssessmentResultsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulAiAssessmentResultsResponse) GoString() string {
	return s.String()
}

func (s *DescribeVulAiAssessmentResultsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeVulAiAssessmentResultsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeVulAiAssessmentResultsResponse) GetBody() *DescribeVulAiAssessmentResultsResponseBody {
	return s.Body
}

func (s *DescribeVulAiAssessmentResultsResponse) SetHeaders(v map[string]*string) *DescribeVulAiAssessmentResultsResponse {
	s.Headers = v
	return s
}

func (s *DescribeVulAiAssessmentResultsResponse) SetStatusCode(v int32) *DescribeVulAiAssessmentResultsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeVulAiAssessmentResultsResponse) SetBody(v *DescribeVulAiAssessmentResultsResponseBody) *DescribeVulAiAssessmentResultsResponse {
	s.Body = v
	return s
}

func (s *DescribeVulAiAssessmentResultsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
