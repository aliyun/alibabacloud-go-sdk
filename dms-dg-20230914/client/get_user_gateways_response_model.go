// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserGatewaysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetUserGatewaysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetUserGatewaysResponse
	GetStatusCode() *int32
	SetBody(v *GetUserGatewaysResponseBody) *GetUserGatewaysResponse
	GetBody() *GetUserGatewaysResponseBody
}

type GetUserGatewaysResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetUserGatewaysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetUserGatewaysResponse) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewaysResponse) GoString() string {
	return s.String()
}

func (s *GetUserGatewaysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetUserGatewaysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetUserGatewaysResponse) GetBody() *GetUserGatewaysResponseBody {
	return s.Body
}

func (s *GetUserGatewaysResponse) SetHeaders(v map[string]*string) *GetUserGatewaysResponse {
	s.Headers = v
	return s
}

func (s *GetUserGatewaysResponse) SetStatusCode(v int32) *GetUserGatewaysResponse {
	s.StatusCode = &v
	return s
}

func (s *GetUserGatewaysResponse) SetBody(v *GetUserGatewaysResponseBody) *GetUserGatewaysResponse {
	s.Body = v
	return s
}

func (s *GetUserGatewaysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
