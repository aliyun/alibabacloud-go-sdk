// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTerminalGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteTerminalGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteTerminalGroupResponse
	GetStatusCode() *int32
	SetBody(v *DeleteTerminalGroupResponseBody) *DeleteTerminalGroupResponse
	GetBody() *DeleteTerminalGroupResponseBody
}

type DeleteTerminalGroupResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteTerminalGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteTerminalGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteTerminalGroupResponse) GoString() string {
	return s.String()
}

func (s *DeleteTerminalGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteTerminalGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteTerminalGroupResponse) GetBody() *DeleteTerminalGroupResponseBody {
	return s.Body
}

func (s *DeleteTerminalGroupResponse) SetHeaders(v map[string]*string) *DeleteTerminalGroupResponse {
	s.Headers = v
	return s
}

func (s *DeleteTerminalGroupResponse) SetStatusCode(v int32) *DeleteTerminalGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteTerminalGroupResponse) SetBody(v *DeleteTerminalGroupResponseBody) *DeleteTerminalGroupResponse {
	s.Body = v
	return s
}

func (s *DeleteTerminalGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
