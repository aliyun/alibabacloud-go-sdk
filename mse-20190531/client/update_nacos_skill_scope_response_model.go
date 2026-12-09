// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillScopeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateNacosSkillScopeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateNacosSkillScopeResponse
	GetStatusCode() *int32
	SetBody(v *UpdateNacosSkillScopeResponseBody) *UpdateNacosSkillScopeResponse
	GetBody() *UpdateNacosSkillScopeResponseBody
}

type UpdateNacosSkillScopeResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateNacosSkillScopeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateNacosSkillScopeResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillScopeResponse) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillScopeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateNacosSkillScopeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateNacosSkillScopeResponse) GetBody() *UpdateNacosSkillScopeResponseBody {
	return s.Body
}

func (s *UpdateNacosSkillScopeResponse) SetHeaders(v map[string]*string) *UpdateNacosSkillScopeResponse {
	s.Headers = v
	return s
}

func (s *UpdateNacosSkillScopeResponse) SetStatusCode(v int32) *UpdateNacosSkillScopeResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateNacosSkillScopeResponse) SetBody(v *UpdateNacosSkillScopeResponseBody) *UpdateNacosSkillScopeResponse {
	s.Body = v
	return s
}

func (s *UpdateNacosSkillScopeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
