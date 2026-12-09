// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNacosSkillsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListNacosSkillsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListNacosSkillsResponse
	GetStatusCode() *int32
	SetBody(v *ListNacosSkillsResponseBody) *ListNacosSkillsResponse
	GetBody() *ListNacosSkillsResponseBody
}

type ListNacosSkillsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListNacosSkillsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListNacosSkillsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListNacosSkillsResponse) GoString() string {
	return s.String()
}

func (s *ListNacosSkillsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListNacosSkillsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListNacosSkillsResponse) GetBody() *ListNacosSkillsResponseBody {
	return s.Body
}

func (s *ListNacosSkillsResponse) SetHeaders(v map[string]*string) *ListNacosSkillsResponse {
	s.Headers = v
	return s
}

func (s *ListNacosSkillsResponse) SetStatusCode(v int32) *ListNacosSkillsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListNacosSkillsResponse) SetBody(v *ListNacosSkillsResponseBody) *ListNacosSkillsResponse {
	s.Body = v
	return s
}

func (s *ListNacosSkillsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
