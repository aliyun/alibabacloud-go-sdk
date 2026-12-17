// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoSuperResolutionJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitVideoSuperResolutionJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitVideoSuperResolutionJobResponse
	GetStatusCode() *int32
	SetBody(v *SubmitVideoSuperResolutionJobResponseBody) *SubmitVideoSuperResolutionJobResponse
	GetBody() *SubmitVideoSuperResolutionJobResponseBody
}

type SubmitVideoSuperResolutionJobResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitVideoSuperResolutionJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitVideoSuperResolutionJobResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoSuperResolutionJobResponse) GoString() string {
	return s.String()
}

func (s *SubmitVideoSuperResolutionJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitVideoSuperResolutionJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitVideoSuperResolutionJobResponse) GetBody() *SubmitVideoSuperResolutionJobResponseBody {
	return s.Body
}

func (s *SubmitVideoSuperResolutionJobResponse) SetHeaders(v map[string]*string) *SubmitVideoSuperResolutionJobResponse {
	s.Headers = v
	return s
}

func (s *SubmitVideoSuperResolutionJobResponse) SetStatusCode(v int32) *SubmitVideoSuperResolutionJobResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobResponse) SetBody(v *SubmitVideoSuperResolutionJobResponseBody) *SubmitVideoSuperResolutionJobResponse {
	s.Body = v
	return s
}

func (s *SubmitVideoSuperResolutionJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
