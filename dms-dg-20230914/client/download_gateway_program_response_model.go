// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadGatewayProgramResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DownloadGatewayProgramResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DownloadGatewayProgramResponse
	GetStatusCode() *int32
	SetBody(v *DownloadGatewayProgramResponseBody) *DownloadGatewayProgramResponse
	GetBody() *DownloadGatewayProgramResponseBody
}

type DownloadGatewayProgramResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DownloadGatewayProgramResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DownloadGatewayProgramResponse) String() string {
	return dara.Prettify(s)
}

func (s DownloadGatewayProgramResponse) GoString() string {
	return s.String()
}

func (s *DownloadGatewayProgramResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DownloadGatewayProgramResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DownloadGatewayProgramResponse) GetBody() *DownloadGatewayProgramResponseBody {
	return s.Body
}

func (s *DownloadGatewayProgramResponse) SetHeaders(v map[string]*string) *DownloadGatewayProgramResponse {
	s.Headers = v
	return s
}

func (s *DownloadGatewayProgramResponse) SetStatusCode(v int32) *DownloadGatewayProgramResponse {
	s.StatusCode = &v
	return s
}

func (s *DownloadGatewayProgramResponse) SetBody(v *DownloadGatewayProgramResponseBody) *DownloadGatewayProgramResponse {
	s.Body = v
	return s
}

func (s *DownloadGatewayProgramResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
