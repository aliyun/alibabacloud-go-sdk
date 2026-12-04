// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantSettingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTenantSettingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTenantSettingResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTenantSettingResponseBody) *UpdateTenantSettingResponse
	GetBody() *UpdateTenantSettingResponseBody
}

type UpdateTenantSettingResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTenantSettingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTenantSettingResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantSettingResponse) GoString() string {
	return s.String()
}

func (s *UpdateTenantSettingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTenantSettingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTenantSettingResponse) GetBody() *UpdateTenantSettingResponseBody {
	return s.Body
}

func (s *UpdateTenantSettingResponse) SetHeaders(v map[string]*string) *UpdateTenantSettingResponse {
	s.Headers = v
	return s
}

func (s *UpdateTenantSettingResponse) SetStatusCode(v int32) *UpdateTenantSettingResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTenantSettingResponse) SetBody(v *UpdateTenantSettingResponseBody) *UpdateTenantSettingResponse {
	s.Body = v
	return s
}

func (s *UpdateTenantSettingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
