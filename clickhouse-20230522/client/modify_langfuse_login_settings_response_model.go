// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLangfuseLoginSettingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyLangfuseLoginSettingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyLangfuseLoginSettingsResponse
	GetStatusCode() *int32
	SetBody(v *ModifyLangfuseLoginSettingsResponseBody) *ModifyLangfuseLoginSettingsResponse
	GetBody() *ModifyLangfuseLoginSettingsResponseBody
}

type ModifyLangfuseLoginSettingsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyLangfuseLoginSettingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyLangfuseLoginSettingsResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyLangfuseLoginSettingsResponse) GoString() string {
	return s.String()
}

func (s *ModifyLangfuseLoginSettingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyLangfuseLoginSettingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyLangfuseLoginSettingsResponse) GetBody() *ModifyLangfuseLoginSettingsResponseBody {
	return s.Body
}

func (s *ModifyLangfuseLoginSettingsResponse) SetHeaders(v map[string]*string) *ModifyLangfuseLoginSettingsResponse {
	s.Headers = v
	return s
}

func (s *ModifyLangfuseLoginSettingsResponse) SetStatusCode(v int32) *ModifyLangfuseLoginSettingsResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyLangfuseLoginSettingsResponse) SetBody(v *ModifyLangfuseLoginSettingsResponseBody) *ModifyLangfuseLoginSettingsResponse {
	s.Body = v
	return s
}

func (s *ModifyLangfuseLoginSettingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
