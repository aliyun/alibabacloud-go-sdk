// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForcePublishNacosSkillVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ForcePublishNacosSkillVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ForcePublishNacosSkillVersionResponse
	GetStatusCode() *int32
	SetBody(v *ForcePublishNacosSkillVersionResponseBody) *ForcePublishNacosSkillVersionResponse
	GetBody() *ForcePublishNacosSkillVersionResponseBody
}

type ForcePublishNacosSkillVersionResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ForcePublishNacosSkillVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ForcePublishNacosSkillVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s ForcePublishNacosSkillVersionResponse) GoString() string {
	return s.String()
}

func (s *ForcePublishNacosSkillVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ForcePublishNacosSkillVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ForcePublishNacosSkillVersionResponse) GetBody() *ForcePublishNacosSkillVersionResponseBody {
	return s.Body
}

func (s *ForcePublishNacosSkillVersionResponse) SetHeaders(v map[string]*string) *ForcePublishNacosSkillVersionResponse {
	s.Headers = v
	return s
}

func (s *ForcePublishNacosSkillVersionResponse) SetStatusCode(v int32) *ForcePublishNacosSkillVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *ForcePublishNacosSkillVersionResponse) SetBody(v *ForcePublishNacosSkillVersionResponseBody) *ForcePublishNacosSkillVersionResponse {
	s.Body = v
	return s
}

func (s *ForcePublishNacosSkillVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
