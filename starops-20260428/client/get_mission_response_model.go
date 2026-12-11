// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMissionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMissionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMissionResponse
	GetStatusCode() *int32
	SetBody(v *GetMissionResponseBody) *GetMissionResponse
	GetBody() *GetMissionResponseBody
}

type GetMissionResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMissionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMissionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponse) GoString() string {
	return s.String()
}

func (s *GetMissionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMissionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMissionResponse) GetBody() *GetMissionResponseBody {
	return s.Body
}

func (s *GetMissionResponse) SetHeaders(v map[string]*string) *GetMissionResponse {
	s.Headers = v
	return s
}

func (s *GetMissionResponse) SetStatusCode(v int32) *GetMissionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMissionResponse) SetBody(v *GetMissionResponseBody) *GetMissionResponse {
	s.Body = v
	return s
}

func (s *GetMissionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
