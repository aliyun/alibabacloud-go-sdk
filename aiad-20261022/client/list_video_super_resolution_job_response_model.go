// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVideoSuperResolutionJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListVideoSuperResolutionJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListVideoSuperResolutionJobResponse
	GetStatusCode() *int32
	SetBody(v *ListVideoSuperResolutionJobResponseBody) *ListVideoSuperResolutionJobResponse
	GetBody() *ListVideoSuperResolutionJobResponseBody
}

type ListVideoSuperResolutionJobResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListVideoSuperResolutionJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListVideoSuperResolutionJobResponse) String() string {
	return dara.Prettify(s)
}

func (s ListVideoSuperResolutionJobResponse) GoString() string {
	return s.String()
}

func (s *ListVideoSuperResolutionJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListVideoSuperResolutionJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListVideoSuperResolutionJobResponse) GetBody() *ListVideoSuperResolutionJobResponseBody {
	return s.Body
}

func (s *ListVideoSuperResolutionJobResponse) SetHeaders(v map[string]*string) *ListVideoSuperResolutionJobResponse {
	s.Headers = v
	return s
}

func (s *ListVideoSuperResolutionJobResponse) SetStatusCode(v int32) *ListVideoSuperResolutionJobResponse {
	s.StatusCode = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponse) SetBody(v *ListVideoSuperResolutionJobResponseBody) *ListVideoSuperResolutionJobResponse {
	s.Body = v
	return s
}

func (s *ListVideoSuperResolutionJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
