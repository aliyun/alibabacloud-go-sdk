// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayBlockVolumeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateGatewayBlockVolumeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateGatewayBlockVolumeResponse
	GetStatusCode() *int32
	SetBody(v *UpdateGatewayBlockVolumeResponseBody) *UpdateGatewayBlockVolumeResponse
	GetBody() *UpdateGatewayBlockVolumeResponseBody
}

type UpdateGatewayBlockVolumeResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateGatewayBlockVolumeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateGatewayBlockVolumeResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayBlockVolumeResponse) GoString() string {
	return s.String()
}

func (s *UpdateGatewayBlockVolumeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateGatewayBlockVolumeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateGatewayBlockVolumeResponse) GetBody() *UpdateGatewayBlockVolumeResponseBody {
	return s.Body
}

func (s *UpdateGatewayBlockVolumeResponse) SetHeaders(v map[string]*string) *UpdateGatewayBlockVolumeResponse {
	s.Headers = v
	return s
}

func (s *UpdateGatewayBlockVolumeResponse) SetStatusCode(v int32) *UpdateGatewayBlockVolumeResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateGatewayBlockVolumeResponse) SetBody(v *UpdateGatewayBlockVolumeResponseBody) *UpdateGatewayBlockVolumeResponse {
	s.Body = v
	return s
}

func (s *UpdateGatewayBlockVolumeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
