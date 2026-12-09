// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNacosSkillResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteNacosSkillResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteNacosSkillResponse
	GetStatusCode() *int32
	SetBody(v *DeleteNacosSkillResponseBody) *DeleteNacosSkillResponse
	GetBody() *DeleteNacosSkillResponseBody
}

type DeleteNacosSkillResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteNacosSkillResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteNacosSkillResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteNacosSkillResponse) GoString() string {
	return s.String()
}

func (s *DeleteNacosSkillResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteNacosSkillResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteNacosSkillResponse) GetBody() *DeleteNacosSkillResponseBody {
	return s.Body
}

func (s *DeleteNacosSkillResponse) SetHeaders(v map[string]*string) *DeleteNacosSkillResponse {
	s.Headers = v
	return s
}

func (s *DeleteNacosSkillResponse) SetStatusCode(v int32) *DeleteNacosSkillResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteNacosSkillResponse) SetBody(v *DeleteNacosSkillResponseBody) *DeleteNacosSkillResponse {
	s.Body = v
	return s
}

func (s *DeleteNacosSkillResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
