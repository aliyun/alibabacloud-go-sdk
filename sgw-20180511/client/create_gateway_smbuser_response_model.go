// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewaySMBUserResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateGatewaySMBUserResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateGatewaySMBUserResponse
	GetStatusCode() *int32
	SetBody(v *CreateGatewaySMBUserResponseBody) *CreateGatewaySMBUserResponse
	GetBody() *CreateGatewaySMBUserResponseBody
}

type CreateGatewaySMBUserResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateGatewaySMBUserResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateGatewaySMBUserResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewaySMBUserResponse) GoString() string {
	return s.String()
}

func (s *CreateGatewaySMBUserResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateGatewaySMBUserResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateGatewaySMBUserResponse) GetBody() *CreateGatewaySMBUserResponseBody {
	return s.Body
}

func (s *CreateGatewaySMBUserResponse) SetHeaders(v map[string]*string) *CreateGatewaySMBUserResponse {
	s.Headers = v
	return s
}

func (s *CreateGatewaySMBUserResponse) SetStatusCode(v int32) *CreateGatewaySMBUserResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateGatewaySMBUserResponse) SetBody(v *CreateGatewaySMBUserResponseBody) *CreateGatewaySMBUserResponse {
	s.Body = v
	return s
}

func (s *CreateGatewaySMBUserResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
