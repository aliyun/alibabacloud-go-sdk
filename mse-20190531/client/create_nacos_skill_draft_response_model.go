// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNacosSkillDraftResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateNacosSkillDraftResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateNacosSkillDraftResponse
	GetStatusCode() *int32
	SetBody(v *CreateNacosSkillDraftResponseBody) *CreateNacosSkillDraftResponse
	GetBody() *CreateNacosSkillDraftResponseBody
}

type CreateNacosSkillDraftResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateNacosSkillDraftResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateNacosSkillDraftResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateNacosSkillDraftResponse) GoString() string {
	return s.String()
}

func (s *CreateNacosSkillDraftResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateNacosSkillDraftResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateNacosSkillDraftResponse) GetBody() *CreateNacosSkillDraftResponseBody {
	return s.Body
}

func (s *CreateNacosSkillDraftResponse) SetHeaders(v map[string]*string) *CreateNacosSkillDraftResponse {
	s.Headers = v
	return s
}

func (s *CreateNacosSkillDraftResponse) SetStatusCode(v int32) *CreateNacosSkillDraftResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateNacosSkillDraftResponse) SetBody(v *CreateNacosSkillDraftResponseBody) *CreateNacosSkillDraftResponse {
	s.Body = v
	return s
}

func (s *CreateNacosSkillDraftResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
