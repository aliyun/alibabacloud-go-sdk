// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAiGenerationWithSuperResolutionJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitAiGenerationWithSuperResolutionJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitAiGenerationWithSuperResolutionJobResponse
	GetStatusCode() *int32
	SetBody(v *SubmitAiGenerationWithSuperResolutionJobResponseBody) *SubmitAiGenerationWithSuperResolutionJobResponse
	GetBody() *SubmitAiGenerationWithSuperResolutionJobResponseBody
}

type SubmitAiGenerationWithSuperResolutionJobResponse struct {
	Headers    map[string]*string                                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitAiGenerationWithSuperResolutionJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitAiGenerationWithSuperResolutionJobResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitAiGenerationWithSuperResolutionJobResponse) GoString() string {
	return s.String()
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponse) GetBody() *SubmitAiGenerationWithSuperResolutionJobResponseBody {
	return s.Body
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponse) SetHeaders(v map[string]*string) *SubmitAiGenerationWithSuperResolutionJobResponse {
	s.Headers = v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponse) SetStatusCode(v int32) *SubmitAiGenerationWithSuperResolutionJobResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponse) SetBody(v *SubmitAiGenerationWithSuperResolutionJobResponseBody) *SubmitAiGenerationWithSuperResolutionJobResponse {
	s.Body = v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
