// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishNacosSkillVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PublishNacosSkillVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PublishNacosSkillVersionResponse
	GetStatusCode() *int32
	SetBody(v *PublishNacosSkillVersionResponseBody) *PublishNacosSkillVersionResponse
	GetBody() *PublishNacosSkillVersionResponseBody
}

type PublishNacosSkillVersionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PublishNacosSkillVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PublishNacosSkillVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s PublishNacosSkillVersionResponse) GoString() string {
	return s.String()
}

func (s *PublishNacosSkillVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PublishNacosSkillVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PublishNacosSkillVersionResponse) GetBody() *PublishNacosSkillVersionResponseBody {
	return s.Body
}

func (s *PublishNacosSkillVersionResponse) SetHeaders(v map[string]*string) *PublishNacosSkillVersionResponse {
	s.Headers = v
	return s
}

func (s *PublishNacosSkillVersionResponse) SetStatusCode(v int32) *PublishNacosSkillVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *PublishNacosSkillVersionResponse) SetBody(v *PublishNacosSkillVersionResponseBody) *PublishNacosSkillVersionResponse {
	s.Body = v
	return s
}

func (s *PublishNacosSkillVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
