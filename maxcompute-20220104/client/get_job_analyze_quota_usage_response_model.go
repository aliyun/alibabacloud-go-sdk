// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobAnalyzeQuotaUsageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobAnalyzeQuotaUsageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobAnalyzeQuotaUsageResponse
	GetStatusCode() *int32
	SetBody(v *GetJobAnalyzeQuotaUsageResponseBody) *GetJobAnalyzeQuotaUsageResponse
	GetBody() *GetJobAnalyzeQuotaUsageResponseBody
}

type GetJobAnalyzeQuotaUsageResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobAnalyzeQuotaUsageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobAnalyzeQuotaUsageResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaUsageResponse) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaUsageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobAnalyzeQuotaUsageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobAnalyzeQuotaUsageResponse) GetBody() *GetJobAnalyzeQuotaUsageResponseBody {
	return s.Body
}

func (s *GetJobAnalyzeQuotaUsageResponse) SetHeaders(v map[string]*string) *GetJobAnalyzeQuotaUsageResponse {
	s.Headers = v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponse) SetStatusCode(v int32) *GetJobAnalyzeQuotaUsageResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponse) SetBody(v *GetJobAnalyzeQuotaUsageResponseBody) *GetJobAnalyzeQuotaUsageResponse {
	s.Body = v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
