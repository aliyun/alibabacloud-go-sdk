// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoSuperResolutionJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetVideoSuperResolutionJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetVideoSuperResolutionJobResponse
	GetStatusCode() *int32
	SetBody(v *GetVideoSuperResolutionJobResponseBody) *GetVideoSuperResolutionJobResponse
	GetBody() *GetVideoSuperResolutionJobResponseBody
}

type GetVideoSuperResolutionJobResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetVideoSuperResolutionJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetVideoSuperResolutionJobResponse) String() string {
	return dara.Prettify(s)
}

func (s GetVideoSuperResolutionJobResponse) GoString() string {
	return s.String()
}

func (s *GetVideoSuperResolutionJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetVideoSuperResolutionJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetVideoSuperResolutionJobResponse) GetBody() *GetVideoSuperResolutionJobResponseBody {
	return s.Body
}

func (s *GetVideoSuperResolutionJobResponse) SetHeaders(v map[string]*string) *GetVideoSuperResolutionJobResponse {
	s.Headers = v
	return s
}

func (s *GetVideoSuperResolutionJobResponse) SetStatusCode(v int32) *GetVideoSuperResolutionJobResponse {
	s.StatusCode = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponse) SetBody(v *GetVideoSuperResolutionJobResponseBody) *GetVideoSuperResolutionJobResponse {
	s.Body = v
	return s
}

func (s *GetVideoSuperResolutionJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
