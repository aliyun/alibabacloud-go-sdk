// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartDesktopsInGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StartDesktopsInGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StartDesktopsInGroupResponse
	GetStatusCode() *int32
	SetBody(v *StartDesktopsInGroupResponseBody) *StartDesktopsInGroupResponse
	GetBody() *StartDesktopsInGroupResponseBody
}

type StartDesktopsInGroupResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StartDesktopsInGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StartDesktopsInGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s StartDesktopsInGroupResponse) GoString() string {
	return s.String()
}

func (s *StartDesktopsInGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StartDesktopsInGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StartDesktopsInGroupResponse) GetBody() *StartDesktopsInGroupResponseBody {
	return s.Body
}

func (s *StartDesktopsInGroupResponse) SetHeaders(v map[string]*string) *StartDesktopsInGroupResponse {
	s.Headers = v
	return s
}

func (s *StartDesktopsInGroupResponse) SetStatusCode(v int32) *StartDesktopsInGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *StartDesktopsInGroupResponse) SetBody(v *StartDesktopsInGroupResponseBody) *StartDesktopsInGroupResponse {
	s.Body = v
	return s
}

func (s *StartDesktopsInGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
