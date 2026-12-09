// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitNacosSkillVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitNacosSkillVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitNacosSkillVersionResponse
	GetStatusCode() *int32
	SetBody(v *SubmitNacosSkillVersionResponseBody) *SubmitNacosSkillVersionResponse
	GetBody() *SubmitNacosSkillVersionResponseBody
}

type SubmitNacosSkillVersionResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitNacosSkillVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitNacosSkillVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitNacosSkillVersionResponse) GoString() string {
	return s.String()
}

func (s *SubmitNacosSkillVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitNacosSkillVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitNacosSkillVersionResponse) GetBody() *SubmitNacosSkillVersionResponseBody {
	return s.Body
}

func (s *SubmitNacosSkillVersionResponse) SetHeaders(v map[string]*string) *SubmitNacosSkillVersionResponse {
	s.Headers = v
	return s
}

func (s *SubmitNacosSkillVersionResponse) SetStatusCode(v int32) *SubmitNacosSkillVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitNacosSkillVersionResponse) SetBody(v *SubmitNacosSkillVersionResponseBody) *SubmitNacosSkillVersionResponse {
	s.Body = v
	return s
}

func (s *SubmitNacosSkillVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
