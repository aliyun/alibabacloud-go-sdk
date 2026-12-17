// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiGenerationWithSuperResolutionJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAiGenerationWithSuperResolutionJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAiGenerationWithSuperResolutionJobResponse
	GetStatusCode() *int32
	SetBody(v *ListAiGenerationWithSuperResolutionJobResponseBody) *ListAiGenerationWithSuperResolutionJobResponse
	GetBody() *ListAiGenerationWithSuperResolutionJobResponseBody
}

type ListAiGenerationWithSuperResolutionJobResponse struct {
	Headers    map[string]*string                                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAiGenerationWithSuperResolutionJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAiGenerationWithSuperResolutionJobResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobResponse) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAiGenerationWithSuperResolutionJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAiGenerationWithSuperResolutionJobResponse) GetBody() *ListAiGenerationWithSuperResolutionJobResponseBody {
	return s.Body
}

func (s *ListAiGenerationWithSuperResolutionJobResponse) SetHeaders(v map[string]*string) *ListAiGenerationWithSuperResolutionJobResponse {
	s.Headers = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponse) SetStatusCode(v int32) *ListAiGenerationWithSuperResolutionJobResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponse) SetBody(v *ListAiGenerationWithSuperResolutionJobResponseBody) *ListAiGenerationWithSuperResolutionJobResponse {
	s.Body = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
