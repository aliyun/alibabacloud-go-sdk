// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyP2pDesktopEgressModeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyP2pDesktopEgressModeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyP2pDesktopEgressModeResponse
	GetStatusCode() *int32
	SetBody(v *ModifyP2pDesktopEgressModeResponseBody) *ModifyP2pDesktopEgressModeResponse
	GetBody() *ModifyP2pDesktopEgressModeResponseBody
}

type ModifyP2pDesktopEgressModeResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyP2pDesktopEgressModeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyP2pDesktopEgressModeResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyP2pDesktopEgressModeResponse) GoString() string {
	return s.String()
}

func (s *ModifyP2pDesktopEgressModeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyP2pDesktopEgressModeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyP2pDesktopEgressModeResponse) GetBody() *ModifyP2pDesktopEgressModeResponseBody {
	return s.Body
}

func (s *ModifyP2pDesktopEgressModeResponse) SetHeaders(v map[string]*string) *ModifyP2pDesktopEgressModeResponse {
	s.Headers = v
	return s
}

func (s *ModifyP2pDesktopEgressModeResponse) SetStatusCode(v int32) *ModifyP2pDesktopEgressModeResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyP2pDesktopEgressModeResponse) SetBody(v *ModifyP2pDesktopEgressModeResponseBody) *ModifyP2pDesktopEgressModeResponse {
	s.Body = v
	return s
}

func (s *ModifyP2pDesktopEgressModeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
