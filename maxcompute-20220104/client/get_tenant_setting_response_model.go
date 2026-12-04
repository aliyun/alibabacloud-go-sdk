// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantSettingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTenantSettingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTenantSettingResponse
	GetStatusCode() *int32
	SetBody(v *GetTenantSettingResponseBody) *GetTenantSettingResponse
	GetBody() *GetTenantSettingResponseBody
}

type GetTenantSettingResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTenantSettingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTenantSettingResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTenantSettingResponse) GoString() string {
	return s.String()
}

func (s *GetTenantSettingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTenantSettingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTenantSettingResponse) GetBody() *GetTenantSettingResponseBody {
	return s.Body
}

func (s *GetTenantSettingResponse) SetHeaders(v map[string]*string) *GetTenantSettingResponse {
	s.Headers = v
	return s
}

func (s *GetTenantSettingResponse) SetStatusCode(v int32) *GetTenantSettingResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTenantSettingResponse) SetBody(v *GetTenantSettingResponseBody) *GetTenantSettingResponse {
	s.Body = v
	return s
}

func (s *GetTenantSettingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
