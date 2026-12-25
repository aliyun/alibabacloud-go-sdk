// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayFileShareWatermarkResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyGatewayFileShareWatermarkResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyGatewayFileShareWatermarkResponse
	GetStatusCode() *int32
	SetBody(v *ModifyGatewayFileShareWatermarkResponseBody) *ModifyGatewayFileShareWatermarkResponse
	GetBody() *ModifyGatewayFileShareWatermarkResponseBody
}

type ModifyGatewayFileShareWatermarkResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyGatewayFileShareWatermarkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyGatewayFileShareWatermarkResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayFileShareWatermarkResponse) GoString() string {
	return s.String()
}

func (s *ModifyGatewayFileShareWatermarkResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyGatewayFileShareWatermarkResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyGatewayFileShareWatermarkResponse) GetBody() *ModifyGatewayFileShareWatermarkResponseBody {
	return s.Body
}

func (s *ModifyGatewayFileShareWatermarkResponse) SetHeaders(v map[string]*string) *ModifyGatewayFileShareWatermarkResponse {
	s.Headers = v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponse) SetStatusCode(v int32) *ModifyGatewayFileShareWatermarkResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponse) SetBody(v *ModifyGatewayFileShareWatermarkResponseBody) *ModifyGatewayFileShareWatermarkResponse {
	s.Body = v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
