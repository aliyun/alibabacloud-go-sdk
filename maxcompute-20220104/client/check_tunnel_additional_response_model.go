// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckTunnelAdditionalResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckTunnelAdditionalResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckTunnelAdditionalResponse
	GetStatusCode() *int32
	SetBody(v *CheckTunnelAdditionalResponseBody) *CheckTunnelAdditionalResponse
	GetBody() *CheckTunnelAdditionalResponseBody
}

type CheckTunnelAdditionalResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckTunnelAdditionalResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckTunnelAdditionalResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckTunnelAdditionalResponse) GoString() string {
	return s.String()
}

func (s *CheckTunnelAdditionalResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckTunnelAdditionalResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckTunnelAdditionalResponse) GetBody() *CheckTunnelAdditionalResponseBody {
	return s.Body
}

func (s *CheckTunnelAdditionalResponse) SetHeaders(v map[string]*string) *CheckTunnelAdditionalResponse {
	s.Headers = v
	return s
}

func (s *CheckTunnelAdditionalResponse) SetStatusCode(v int32) *CheckTunnelAdditionalResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckTunnelAdditionalResponse) SetBody(v *CheckTunnelAdditionalResponseBody) *CheckTunnelAdditionalResponse {
	s.Body = v
	return s
}

func (s *CheckTunnelAdditionalResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
