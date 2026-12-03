// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTemplateSignRelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddTemplateSignRelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddTemplateSignRelResponse
	GetStatusCode() *int32
	SetBody(v *AddTemplateSignRelResponseBody) *AddTemplateSignRelResponse
	GetBody() *AddTemplateSignRelResponseBody
}

type AddTemplateSignRelResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddTemplateSignRelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddTemplateSignRelResponse) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateSignRelResponse) GoString() string {
	return s.String()
}

func (s *AddTemplateSignRelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddTemplateSignRelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddTemplateSignRelResponse) GetBody() *AddTemplateSignRelResponseBody {
	return s.Body
}

func (s *AddTemplateSignRelResponse) SetHeaders(v map[string]*string) *AddTemplateSignRelResponse {
	s.Headers = v
	return s
}

func (s *AddTemplateSignRelResponse) SetStatusCode(v int32) *AddTemplateSignRelResponse {
	s.StatusCode = &v
	return s
}

func (s *AddTemplateSignRelResponse) SetBody(v *AddTemplateSignRelResponseBody) *AddTemplateSignRelResponse {
	s.Body = v
	return s
}

func (s *AddTemplateSignRelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
