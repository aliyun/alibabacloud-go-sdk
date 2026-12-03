// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopDesktopsInGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StopDesktopsInGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StopDesktopsInGroupResponse
	GetStatusCode() *int32
	SetBody(v *StopDesktopsInGroupResponseBody) *StopDesktopsInGroupResponse
	GetBody() *StopDesktopsInGroupResponseBody
}

type StopDesktopsInGroupResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StopDesktopsInGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopDesktopsInGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s StopDesktopsInGroupResponse) GoString() string {
	return s.String()
}

func (s *StopDesktopsInGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StopDesktopsInGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StopDesktopsInGroupResponse) GetBody() *StopDesktopsInGroupResponseBody {
	return s.Body
}

func (s *StopDesktopsInGroupResponse) SetHeaders(v map[string]*string) *StopDesktopsInGroupResponse {
	s.Headers = v
	return s
}

func (s *StopDesktopsInGroupResponse) SetStatusCode(v int32) *StopDesktopsInGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *StopDesktopsInGroupResponse) SetBody(v *StopDesktopsInGroupResponseBody) *StopDesktopsInGroupResponse {
	s.Body = v
	return s
}

func (s *StopDesktopsInGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
