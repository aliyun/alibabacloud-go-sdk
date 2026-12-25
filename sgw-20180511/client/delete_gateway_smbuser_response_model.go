// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewaySMBUserResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGatewaySMBUserResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGatewaySMBUserResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGatewaySMBUserResponseBody) *DeleteGatewaySMBUserResponse
	GetBody() *DeleteGatewaySMBUserResponseBody
}

type DeleteGatewaySMBUserResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGatewaySMBUserResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGatewaySMBUserResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewaySMBUserResponse) GoString() string {
	return s.String()
}

func (s *DeleteGatewaySMBUserResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGatewaySMBUserResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGatewaySMBUserResponse) GetBody() *DeleteGatewaySMBUserResponseBody {
	return s.Body
}

func (s *DeleteGatewaySMBUserResponse) SetHeaders(v map[string]*string) *DeleteGatewaySMBUserResponse {
	s.Headers = v
	return s
}

func (s *DeleteGatewaySMBUserResponse) SetStatusCode(v int32) *DeleteGatewaySMBUserResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGatewaySMBUserResponse) SetBody(v *DeleteGatewaySMBUserResponseBody) *DeleteGatewaySMBUserResponse {
	s.Body = v
	return s
}

func (s *DeleteGatewaySMBUserResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
