// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayFileSharesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGatewayFileSharesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGatewayFileSharesResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGatewayFileSharesResponseBody) *DeleteGatewayFileSharesResponse
	GetBody() *DeleteGatewayFileSharesResponseBody
}

type DeleteGatewayFileSharesResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGatewayFileSharesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGatewayFileSharesResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayFileSharesResponse) GoString() string {
	return s.String()
}

func (s *DeleteGatewayFileSharesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGatewayFileSharesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGatewayFileSharesResponse) GetBody() *DeleteGatewayFileSharesResponseBody {
	return s.Body
}

func (s *DeleteGatewayFileSharesResponse) SetHeaders(v map[string]*string) *DeleteGatewayFileSharesResponse {
	s.Headers = v
	return s
}

func (s *DeleteGatewayFileSharesResponse) SetStatusCode(v int32) *DeleteGatewayFileSharesResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGatewayFileSharesResponse) SetBody(v *DeleteGatewayFileSharesResponseBody) *DeleteGatewayFileSharesResponse {
	s.Body = v
	return s
}

func (s *DeleteGatewayFileSharesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
