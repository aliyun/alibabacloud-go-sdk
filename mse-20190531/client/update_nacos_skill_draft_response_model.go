// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillDraftResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateNacosSkillDraftResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateNacosSkillDraftResponse
	GetStatusCode() *int32
	SetBody(v *UpdateNacosSkillDraftResponseBody) *UpdateNacosSkillDraftResponse
	GetBody() *UpdateNacosSkillDraftResponseBody
}

type UpdateNacosSkillDraftResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateNacosSkillDraftResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateNacosSkillDraftResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillDraftResponse) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillDraftResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateNacosSkillDraftResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateNacosSkillDraftResponse) GetBody() *UpdateNacosSkillDraftResponseBody {
	return s.Body
}

func (s *UpdateNacosSkillDraftResponse) SetHeaders(v map[string]*string) *UpdateNacosSkillDraftResponse {
	s.Headers = v
	return s
}

func (s *UpdateNacosSkillDraftResponse) SetStatusCode(v int32) *UpdateNacosSkillDraftResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateNacosSkillDraftResponse) SetBody(v *UpdateNacosSkillDraftResponseBody) *UpdateNacosSkillDraftResponse {
	s.Body = v
	return s
}

func (s *UpdateNacosSkillDraftResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
