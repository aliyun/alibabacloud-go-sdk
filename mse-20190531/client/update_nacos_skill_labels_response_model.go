// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillLabelsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateNacosSkillLabelsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateNacosSkillLabelsResponse
	GetStatusCode() *int32
	SetBody(v *UpdateNacosSkillLabelsResponseBody) *UpdateNacosSkillLabelsResponse
	GetBody() *UpdateNacosSkillLabelsResponseBody
}

type UpdateNacosSkillLabelsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateNacosSkillLabelsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateNacosSkillLabelsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillLabelsResponse) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillLabelsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateNacosSkillLabelsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateNacosSkillLabelsResponse) GetBody() *UpdateNacosSkillLabelsResponseBody {
	return s.Body
}

func (s *UpdateNacosSkillLabelsResponse) SetHeaders(v map[string]*string) *UpdateNacosSkillLabelsResponse {
	s.Headers = v
	return s
}

func (s *UpdateNacosSkillLabelsResponse) SetStatusCode(v int32) *UpdateNacosSkillLabelsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateNacosSkillLabelsResponse) SetBody(v *UpdateNacosSkillLabelsResponseBody) *UpdateNacosSkillLabelsResponse {
	s.Body = v
	return s
}

func (s *UpdateNacosSkillLabelsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
