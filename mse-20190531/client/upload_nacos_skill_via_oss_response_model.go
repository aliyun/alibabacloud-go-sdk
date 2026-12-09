// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadNacosSkillViaOssResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UploadNacosSkillViaOssResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UploadNacosSkillViaOssResponse
	GetStatusCode() *int32
	SetBody(v *UploadNacosSkillViaOssResponseBody) *UploadNacosSkillViaOssResponse
	GetBody() *UploadNacosSkillViaOssResponseBody
}

type UploadNacosSkillViaOssResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UploadNacosSkillViaOssResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadNacosSkillViaOssResponse) String() string {
	return dara.Prettify(s)
}

func (s UploadNacosSkillViaOssResponse) GoString() string {
	return s.String()
}

func (s *UploadNacosSkillViaOssResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UploadNacosSkillViaOssResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UploadNacosSkillViaOssResponse) GetBody() *UploadNacosSkillViaOssResponseBody {
	return s.Body
}

func (s *UploadNacosSkillViaOssResponse) SetHeaders(v map[string]*string) *UploadNacosSkillViaOssResponse {
	s.Headers = v
	return s
}

func (s *UploadNacosSkillViaOssResponse) SetStatusCode(v int32) *UploadNacosSkillViaOssResponse {
	s.StatusCode = &v
	return s
}

func (s *UploadNacosSkillViaOssResponse) SetBody(v *UploadNacosSkillViaOssResponseBody) *UploadNacosSkillViaOssResponse {
	s.Body = v
	return s
}

func (s *UploadNacosSkillViaOssResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
