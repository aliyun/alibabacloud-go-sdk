// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillBizTagsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateNacosSkillBizTagsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateNacosSkillBizTagsResponse
	GetStatusCode() *int32
	SetBody(v *UpdateNacosSkillBizTagsResponseBody) *UpdateNacosSkillBizTagsResponse
	GetBody() *UpdateNacosSkillBizTagsResponseBody
}

type UpdateNacosSkillBizTagsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateNacosSkillBizTagsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateNacosSkillBizTagsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillBizTagsResponse) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillBizTagsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateNacosSkillBizTagsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateNacosSkillBizTagsResponse) GetBody() *UpdateNacosSkillBizTagsResponseBody {
	return s.Body
}

func (s *UpdateNacosSkillBizTagsResponse) SetHeaders(v map[string]*string) *UpdateNacosSkillBizTagsResponse {
	s.Headers = v
	return s
}

func (s *UpdateNacosSkillBizTagsResponse) SetStatusCode(v int32) *UpdateNacosSkillBizTagsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateNacosSkillBizTagsResponse) SetBody(v *UpdateNacosSkillBizTagsResponseBody) *UpdateNacosSkillBizTagsResponse {
	s.Body = v
	return s
}

func (s *UpdateNacosSkillBizTagsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
