// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserGatewayInstancesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetUserGatewayInstancesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetUserGatewayInstancesResponse
	GetStatusCode() *int32
	SetBody(v *GetUserGatewayInstancesResponseBody) *GetUserGatewayInstancesResponse
	GetBody() *GetUserGatewayInstancesResponseBody
}

type GetUserGatewayInstancesResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetUserGatewayInstancesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetUserGatewayInstancesResponse) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewayInstancesResponse) GoString() string {
	return s.String()
}

func (s *GetUserGatewayInstancesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetUserGatewayInstancesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetUserGatewayInstancesResponse) GetBody() *GetUserGatewayInstancesResponseBody {
	return s.Body
}

func (s *GetUserGatewayInstancesResponse) SetHeaders(v map[string]*string) *GetUserGatewayInstancesResponse {
	s.Headers = v
	return s
}

func (s *GetUserGatewayInstancesResponse) SetStatusCode(v int32) *GetUserGatewayInstancesResponse {
	s.StatusCode = &v
	return s
}

func (s *GetUserGatewayInstancesResponse) SetBody(v *GetUserGatewayInstancesResponseBody) *GetUserGatewayInstancesResponse {
	s.Body = v
	return s
}

func (s *GetUserGatewayInstancesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
