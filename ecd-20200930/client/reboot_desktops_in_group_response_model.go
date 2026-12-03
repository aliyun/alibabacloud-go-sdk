// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRebootDesktopsInGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RebootDesktopsInGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RebootDesktopsInGroupResponse
	GetStatusCode() *int32
	SetBody(v *RebootDesktopsInGroupResponseBody) *RebootDesktopsInGroupResponse
	GetBody() *RebootDesktopsInGroupResponseBody
}

type RebootDesktopsInGroupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RebootDesktopsInGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RebootDesktopsInGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s RebootDesktopsInGroupResponse) GoString() string {
	return s.String()
}

func (s *RebootDesktopsInGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RebootDesktopsInGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RebootDesktopsInGroupResponse) GetBody() *RebootDesktopsInGroupResponseBody {
	return s.Body
}

func (s *RebootDesktopsInGroupResponse) SetHeaders(v map[string]*string) *RebootDesktopsInGroupResponse {
	s.Headers = v
	return s
}

func (s *RebootDesktopsInGroupResponse) SetStatusCode(v int32) *RebootDesktopsInGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *RebootDesktopsInGroupResponse) SetBody(v *RebootDesktopsInGroupResponseBody) *RebootDesktopsInGroupResponse {
	s.Body = v
	return s
}

func (s *RebootDesktopsInGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
