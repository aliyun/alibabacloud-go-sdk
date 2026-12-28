// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMissionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateMissionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateMissionResponse
	GetStatusCode() *int32
	SetBody(v *CreateMissionResponseBody) *CreateMissionResponse
	GetBody() *CreateMissionResponseBody
}

type CreateMissionResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateMissionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateMissionResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionResponse) GoString() string {
	return s.String()
}

func (s *CreateMissionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateMissionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateMissionResponse) GetBody() *CreateMissionResponseBody {
	return s.Body
}

func (s *CreateMissionResponse) SetHeaders(v map[string]*string) *CreateMissionResponse {
	s.Headers = v
	return s
}

func (s *CreateMissionResponse) SetStatusCode(v int32) *CreateMissionResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateMissionResponse) SetBody(v *CreateMissionResponseBody) *CreateMissionResponse {
	s.Body = v
	return s
}

func (s *CreateMissionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
