// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSkillMetaResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSkillMetaResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSkillMetaResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSkillMetaResponseBody) *UpdateSkillMetaResponse
	GetBody() *UpdateSkillMetaResponseBody
}

type UpdateSkillMetaResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSkillMetaResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSkillMetaResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSkillMetaResponse) GoString() string {
	return s.String()
}

func (s *UpdateSkillMetaResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSkillMetaResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSkillMetaResponse) GetBody() *UpdateSkillMetaResponseBody {
	return s.Body
}

func (s *UpdateSkillMetaResponse) SetHeaders(v map[string]*string) *UpdateSkillMetaResponse {
	s.Headers = v
	return s
}

func (s *UpdateSkillMetaResponse) SetStatusCode(v int32) *UpdateSkillMetaResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSkillMetaResponse) SetBody(v *UpdateSkillMetaResponseBody) *UpdateSkillMetaResponse {
	s.Body = v
	return s
}

func (s *UpdateSkillMetaResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
