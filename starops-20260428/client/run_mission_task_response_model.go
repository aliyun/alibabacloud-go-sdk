// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunMissionTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RunMissionTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RunMissionTaskResponse
	GetStatusCode() *int32
	SetBody(v *RunMissionTaskResponseBody) *RunMissionTaskResponse
	GetBody() *RunMissionTaskResponseBody
}

type RunMissionTaskResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RunMissionTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RunMissionTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s RunMissionTaskResponse) GoString() string {
	return s.String()
}

func (s *RunMissionTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RunMissionTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RunMissionTaskResponse) GetBody() *RunMissionTaskResponseBody {
	return s.Body
}

func (s *RunMissionTaskResponse) SetHeaders(v map[string]*string) *RunMissionTaskResponse {
	s.Headers = v
	return s
}

func (s *RunMissionTaskResponse) SetStatusCode(v int32) *RunMissionTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *RunMissionTaskResponse) SetBody(v *RunMissionTaskResponseBody) *RunMissionTaskResponse {
	s.Body = v
	return s
}

func (s *RunMissionTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
