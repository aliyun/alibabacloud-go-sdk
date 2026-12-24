// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindUserGatewayByIdResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FindUserGatewayByIdResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FindUserGatewayByIdResponse
	GetStatusCode() *int32
	SetBody(v *FindUserGatewayByIdResponseBody) *FindUserGatewayByIdResponse
	GetBody() *FindUserGatewayByIdResponseBody
}

type FindUserGatewayByIdResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FindUserGatewayByIdResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FindUserGatewayByIdResponse) String() string {
	return dara.Prettify(s)
}

func (s FindUserGatewayByIdResponse) GoString() string {
	return s.String()
}

func (s *FindUserGatewayByIdResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FindUserGatewayByIdResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FindUserGatewayByIdResponse) GetBody() *FindUserGatewayByIdResponseBody {
	return s.Body
}

func (s *FindUserGatewayByIdResponse) SetHeaders(v map[string]*string) *FindUserGatewayByIdResponse {
	s.Headers = v
	return s
}

func (s *FindUserGatewayByIdResponse) SetStatusCode(v int32) *FindUserGatewayByIdResponse {
	s.StatusCode = &v
	return s
}

func (s *FindUserGatewayByIdResponse) SetBody(v *FindUserGatewayByIdResponseBody) *FindUserGatewayByIdResponse {
	s.Body = v
	return s
}

func (s *FindUserGatewayByIdResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
