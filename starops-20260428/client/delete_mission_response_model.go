// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMissionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteMissionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteMissionResponse
	GetStatusCode() *int32
	SetBody(v *DeleteMissionResponseBody) *DeleteMissionResponse
	GetBody() *DeleteMissionResponseBody
}

type DeleteMissionResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteMissionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteMissionResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteMissionResponse) GoString() string {
	return s.String()
}

func (s *DeleteMissionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteMissionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteMissionResponse) GetBody() *DeleteMissionResponseBody {
	return s.Body
}

func (s *DeleteMissionResponse) SetHeaders(v map[string]*string) *DeleteMissionResponse {
	s.Headers = v
	return s
}

func (s *DeleteMissionResponse) SetStatusCode(v int32) *DeleteMissionResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteMissionResponse) SetBody(v *DeleteMissionResponseBody) *DeleteMissionResponse {
	s.Body = v
	return s
}

func (s *DeleteMissionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
