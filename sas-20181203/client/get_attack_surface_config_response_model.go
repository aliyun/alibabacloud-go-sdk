// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackSurfaceConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAttackSurfaceConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAttackSurfaceConfigResponse
	GetStatusCode() *int32
	SetBody(v *GetAttackSurfaceConfigResponseBody) *GetAttackSurfaceConfigResponse
	GetBody() *GetAttackSurfaceConfigResponseBody
}

type GetAttackSurfaceConfigResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAttackSurfaceConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAttackSurfaceConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAttackSurfaceConfigResponse) GoString() string {
	return s.String()
}

func (s *GetAttackSurfaceConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAttackSurfaceConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAttackSurfaceConfigResponse) GetBody() *GetAttackSurfaceConfigResponseBody {
	return s.Body
}

func (s *GetAttackSurfaceConfigResponse) SetHeaders(v map[string]*string) *GetAttackSurfaceConfigResponse {
	s.Headers = v
	return s
}

func (s *GetAttackSurfaceConfigResponse) SetStatusCode(v int32) *GetAttackSurfaceConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAttackSurfaceConfigResponse) SetBody(v *GetAttackSurfaceConfigResponseBody) *GetAttackSurfaceConfigResponse {
	s.Body = v
	return s
}

func (s *GetAttackSurfaceConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
