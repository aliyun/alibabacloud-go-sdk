// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTemplateSignRelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteTemplateSignRelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteTemplateSignRelResponse
	GetStatusCode() *int32
	SetBody(v *DeleteTemplateSignRelResponseBody) *DeleteTemplateSignRelResponse
	GetBody() *DeleteTemplateSignRelResponseBody
}

type DeleteTemplateSignRelResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteTemplateSignRelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteTemplateSignRelResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteTemplateSignRelResponse) GoString() string {
	return s.String()
}

func (s *DeleteTemplateSignRelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteTemplateSignRelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteTemplateSignRelResponse) GetBody() *DeleteTemplateSignRelResponseBody {
	return s.Body
}

func (s *DeleteTemplateSignRelResponse) SetHeaders(v map[string]*string) *DeleteTemplateSignRelResponse {
	s.Headers = v
	return s
}

func (s *DeleteTemplateSignRelResponse) SetStatusCode(v int32) *DeleteTemplateSignRelResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteTemplateSignRelResponse) SetBody(v *DeleteTemplateSignRelResponseBody) *DeleteTemplateSignRelResponse {
	s.Body = v
	return s
}

func (s *DeleteTemplateSignRelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
