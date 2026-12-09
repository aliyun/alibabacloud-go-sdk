// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRedraftNacosSkillVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RedraftNacosSkillVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RedraftNacosSkillVersionResponse
	GetStatusCode() *int32
	SetBody(v *RedraftNacosSkillVersionResponseBody) *RedraftNacosSkillVersionResponse
	GetBody() *RedraftNacosSkillVersionResponseBody
}

type RedraftNacosSkillVersionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RedraftNacosSkillVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RedraftNacosSkillVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s RedraftNacosSkillVersionResponse) GoString() string {
	return s.String()
}

func (s *RedraftNacosSkillVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RedraftNacosSkillVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RedraftNacosSkillVersionResponse) GetBody() *RedraftNacosSkillVersionResponseBody {
	return s.Body
}

func (s *RedraftNacosSkillVersionResponse) SetHeaders(v map[string]*string) *RedraftNacosSkillVersionResponse {
	s.Headers = v
	return s
}

func (s *RedraftNacosSkillVersionResponse) SetStatusCode(v int32) *RedraftNacosSkillVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *RedraftNacosSkillVersionResponse) SetBody(v *RedraftNacosSkillVersionResponseBody) *RedraftNacosSkillVersionResponse {
	s.Body = v
	return s
}

func (s *RedraftNacosSkillVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
