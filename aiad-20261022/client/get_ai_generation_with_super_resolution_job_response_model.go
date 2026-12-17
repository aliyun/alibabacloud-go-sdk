// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAiGenerationWithSuperResolutionJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAiGenerationWithSuperResolutionJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAiGenerationWithSuperResolutionJobResponse
	GetStatusCode() *int32
	SetBody(v *GetAiGenerationWithSuperResolutionJobResponseBody) *GetAiGenerationWithSuperResolutionJobResponse
	GetBody() *GetAiGenerationWithSuperResolutionJobResponseBody
}

type GetAiGenerationWithSuperResolutionJobResponse struct {
	Headers    map[string]*string                                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAiGenerationWithSuperResolutionJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAiGenerationWithSuperResolutionJobResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobResponse) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAiGenerationWithSuperResolutionJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAiGenerationWithSuperResolutionJobResponse) GetBody() *GetAiGenerationWithSuperResolutionJobResponseBody {
	return s.Body
}

func (s *GetAiGenerationWithSuperResolutionJobResponse) SetHeaders(v map[string]*string) *GetAiGenerationWithSuperResolutionJobResponse {
	s.Headers = v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponse) SetStatusCode(v int32) *GetAiGenerationWithSuperResolutionJobResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponse) SetBody(v *GetAiGenerationWithSuperResolutionJobResponseBody) *GetAiGenerationWithSuperResolutionJobResponse {
	s.Body = v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
