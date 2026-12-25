// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayBlockVolumesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGatewayBlockVolumesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGatewayBlockVolumesResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGatewayBlockVolumesResponseBody) *DeleteGatewayBlockVolumesResponse
	GetBody() *DeleteGatewayBlockVolumesResponseBody
}

type DeleteGatewayBlockVolumesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGatewayBlockVolumesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGatewayBlockVolumesResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayBlockVolumesResponse) GoString() string {
	return s.String()
}

func (s *DeleteGatewayBlockVolumesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGatewayBlockVolumesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGatewayBlockVolumesResponse) GetBody() *DeleteGatewayBlockVolumesResponseBody {
	return s.Body
}

func (s *DeleteGatewayBlockVolumesResponse) SetHeaders(v map[string]*string) *DeleteGatewayBlockVolumesResponse {
	s.Headers = v
	return s
}

func (s *DeleteGatewayBlockVolumesResponse) SetStatusCode(v int32) *DeleteGatewayBlockVolumesResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGatewayBlockVolumesResponse) SetBody(v *DeleteGatewayBlockVolumesResponseBody) *DeleteGatewayBlockVolumesResponse {
	s.Body = v
	return s
}

func (s *DeleteGatewayBlockVolumesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
