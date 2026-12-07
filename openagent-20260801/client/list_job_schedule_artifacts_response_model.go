// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListJobScheduleArtifactsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListJobScheduleArtifactsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListJobScheduleArtifactsResponse
	GetStatusCode() *int32
	SetBody(v *ListJobScheduleArtifactsResponseBody) *ListJobScheduleArtifactsResponse
	GetBody() *ListJobScheduleArtifactsResponseBody
}

type ListJobScheduleArtifactsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListJobScheduleArtifactsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListJobScheduleArtifactsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListJobScheduleArtifactsResponse) GoString() string {
	return s.String()
}

func (s *ListJobScheduleArtifactsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListJobScheduleArtifactsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListJobScheduleArtifactsResponse) GetBody() *ListJobScheduleArtifactsResponseBody {
	return s.Body
}

func (s *ListJobScheduleArtifactsResponse) SetHeaders(v map[string]*string) *ListJobScheduleArtifactsResponse {
	s.Headers = v
	return s
}

func (s *ListJobScheduleArtifactsResponse) SetStatusCode(v int32) *ListJobScheduleArtifactsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListJobScheduleArtifactsResponse) SetBody(v *ListJobScheduleArtifactsResponseBody) *ListJobScheduleArtifactsResponse {
	s.Body = v
	return s
}

func (s *ListJobScheduleArtifactsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
