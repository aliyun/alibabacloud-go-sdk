// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMissionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateMissionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateMissionResponse
	GetStatusCode() *int32
	SetBody(v *UpdateMissionResponseBody) *UpdateMissionResponse
	GetBody() *UpdateMissionResponseBody
}

type UpdateMissionResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateMissionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateMissionResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionResponse) GoString() string {
	return s.String()
}

func (s *UpdateMissionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateMissionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateMissionResponse) GetBody() *UpdateMissionResponseBody {
	return s.Body
}

func (s *UpdateMissionResponse) SetHeaders(v map[string]*string) *UpdateMissionResponse {
	s.Headers = v
	return s
}

func (s *UpdateMissionResponse) SetStatusCode(v int32) *UpdateMissionResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateMissionResponse) SetBody(v *UpdateMissionResponseBody) *UpdateMissionResponse {
	s.Body = v
	return s
}

func (s *UpdateMissionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
