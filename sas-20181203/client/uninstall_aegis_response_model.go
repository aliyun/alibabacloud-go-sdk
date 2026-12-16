// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUninstallAegisResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UninstallAegisResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UninstallAegisResponse
	GetStatusCode() *int32
	SetBody(v *UninstallAegisResponseBody) *UninstallAegisResponse
	GetBody() *UninstallAegisResponseBody
}

type UninstallAegisResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UninstallAegisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UninstallAegisResponse) String() string {
	return dara.Prettify(s)
}

func (s UninstallAegisResponse) GoString() string {
	return s.String()
}

func (s *UninstallAegisResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UninstallAegisResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UninstallAegisResponse) GetBody() *UninstallAegisResponseBody {
	return s.Body
}

func (s *UninstallAegisResponse) SetHeaders(v map[string]*string) *UninstallAegisResponse {
	s.Headers = v
	return s
}

func (s *UninstallAegisResponse) SetStatusCode(v int32) *UninstallAegisResponse {
	s.StatusCode = &v
	return s
}

func (s *UninstallAegisResponse) SetBody(v *UninstallAegisResponseBody) *UninstallAegisResponse {
	s.Body = v
	return s
}

func (s *UninstallAegisResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
