// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadGatewayLogResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UploadGatewayLogResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UploadGatewayLogResponse
	GetStatusCode() *int32
	SetBody(v *UploadGatewayLogResponseBody) *UploadGatewayLogResponse
	GetBody() *UploadGatewayLogResponseBody
}

type UploadGatewayLogResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UploadGatewayLogResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadGatewayLogResponse) String() string {
	return dara.Prettify(s)
}

func (s UploadGatewayLogResponse) GoString() string {
	return s.String()
}

func (s *UploadGatewayLogResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UploadGatewayLogResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UploadGatewayLogResponse) GetBody() *UploadGatewayLogResponseBody {
	return s.Body
}

func (s *UploadGatewayLogResponse) SetHeaders(v map[string]*string) *UploadGatewayLogResponse {
	s.Headers = v
	return s
}

func (s *UploadGatewayLogResponse) SetStatusCode(v int32) *UploadGatewayLogResponse {
	s.StatusCode = &v
	return s
}

func (s *UploadGatewayLogResponse) SetBody(v *UploadGatewayLogResponseBody) *UploadGatewayLogResponse {
	s.Body = v
	return s
}

func (s *UploadGatewayLogResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
