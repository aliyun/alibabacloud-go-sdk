// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobAnalyzeQuotaDistributionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobAnalyzeQuotaDistributionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobAnalyzeQuotaDistributionResponse
	GetStatusCode() *int32
	SetBody(v *GetJobAnalyzeQuotaDistributionResponseBody) *GetJobAnalyzeQuotaDistributionResponse
	GetBody() *GetJobAnalyzeQuotaDistributionResponseBody
}

type GetJobAnalyzeQuotaDistributionResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobAnalyzeQuotaDistributionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponse) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobAnalyzeQuotaDistributionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobAnalyzeQuotaDistributionResponse) GetBody() *GetJobAnalyzeQuotaDistributionResponseBody {
	return s.Body
}

func (s *GetJobAnalyzeQuotaDistributionResponse) SetHeaders(v map[string]*string) *GetJobAnalyzeQuotaDistributionResponse {
	s.Headers = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponse) SetStatusCode(v int32) *GetJobAnalyzeQuotaDistributionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponse) SetBody(v *GetJobAnalyzeQuotaDistributionResponseBody) *GetJobAnalyzeQuotaDistributionResponse {
	s.Body = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
