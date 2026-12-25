// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayBlockVolumeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateGatewayBlockVolumeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateGatewayBlockVolumeResponse
	GetStatusCode() *int32
	SetBody(v *CreateGatewayBlockVolumeResponseBody) *CreateGatewayBlockVolumeResponse
	GetBody() *CreateGatewayBlockVolumeResponseBody
}

type CreateGatewayBlockVolumeResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateGatewayBlockVolumeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateGatewayBlockVolumeResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayBlockVolumeResponse) GoString() string {
	return s.String()
}

func (s *CreateGatewayBlockVolumeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateGatewayBlockVolumeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateGatewayBlockVolumeResponse) GetBody() *CreateGatewayBlockVolumeResponseBody {
	return s.Body
}

func (s *CreateGatewayBlockVolumeResponse) SetHeaders(v map[string]*string) *CreateGatewayBlockVolumeResponse {
	s.Headers = v
	return s
}

func (s *CreateGatewayBlockVolumeResponse) SetStatusCode(v int32) *CreateGatewayBlockVolumeResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateGatewayBlockVolumeResponse) SetBody(v *CreateGatewayBlockVolumeResponseBody) *CreateGatewayBlockVolumeResponse {
	s.Body = v
	return s
}

func (s *CreateGatewayBlockVolumeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
