// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineNacosSkillResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OfflineNacosSkillResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OfflineNacosSkillResponse
	GetStatusCode() *int32
	SetBody(v *OfflineNacosSkillResponseBody) *OfflineNacosSkillResponse
	GetBody() *OfflineNacosSkillResponseBody
}

type OfflineNacosSkillResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OfflineNacosSkillResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OfflineNacosSkillResponse) String() string {
	return dara.Prettify(s)
}

func (s OfflineNacosSkillResponse) GoString() string {
	return s.String()
}

func (s *OfflineNacosSkillResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OfflineNacosSkillResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OfflineNacosSkillResponse) GetBody() *OfflineNacosSkillResponseBody {
	return s.Body
}

func (s *OfflineNacosSkillResponse) SetHeaders(v map[string]*string) *OfflineNacosSkillResponse {
	s.Headers = v
	return s
}

func (s *OfflineNacosSkillResponse) SetStatusCode(v int32) *OfflineNacosSkillResponse {
	s.StatusCode = &v
	return s
}

func (s *OfflineNacosSkillResponse) SetBody(v *OfflineNacosSkillResponseBody) *OfflineNacosSkillResponse {
	s.Body = v
	return s
}

func (s *OfflineNacosSkillResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
