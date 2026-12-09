// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnlineNacosSkillResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OnlineNacosSkillResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OnlineNacosSkillResponse
	GetStatusCode() *int32
	SetBody(v *OnlineNacosSkillResponseBody) *OnlineNacosSkillResponse
	GetBody() *OnlineNacosSkillResponseBody
}

type OnlineNacosSkillResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OnlineNacosSkillResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OnlineNacosSkillResponse) String() string {
	return dara.Prettify(s)
}

func (s OnlineNacosSkillResponse) GoString() string {
	return s.String()
}

func (s *OnlineNacosSkillResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OnlineNacosSkillResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OnlineNacosSkillResponse) GetBody() *OnlineNacosSkillResponseBody {
	return s.Body
}

func (s *OnlineNacosSkillResponse) SetHeaders(v map[string]*string) *OnlineNacosSkillResponse {
	s.Headers = v
	return s
}

func (s *OnlineNacosSkillResponse) SetStatusCode(v int32) *OnlineNacosSkillResponse {
	s.StatusCode = &v
	return s
}

func (s *OnlineNacosSkillResponse) SetBody(v *OnlineNacosSkillResponseBody) *OnlineNacosSkillResponse {
	s.Body = v
	return s
}

func (s *OnlineNacosSkillResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
