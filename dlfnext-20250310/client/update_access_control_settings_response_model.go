// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAccessControlSettingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAccessControlSettingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAccessControlSettingsResponse
	GetStatusCode() *int32
}

type UpdateAccessControlSettingsResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s UpdateAccessControlSettingsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAccessControlSettingsResponse) GoString() string {
	return s.String()
}

func (s *UpdateAccessControlSettingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAccessControlSettingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAccessControlSettingsResponse) SetHeaders(v map[string]*string) *UpdateAccessControlSettingsResponse {
	s.Headers = v
	return s
}

func (s *UpdateAccessControlSettingsResponse) SetStatusCode(v int32) *UpdateAccessControlSettingsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAccessControlSettingsResponse) Validate() error {
	return dara.Validate(s)
}
