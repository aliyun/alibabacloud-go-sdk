// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpGetTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpGetTemplateResponse
	GetStatusCode() *int32
	SetBody(v *SddpGetTemplateResponseBody) *SddpGetTemplateResponse
	GetBody() *SddpGetTemplateResponseBody
}

type SddpGetTemplateResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpGetTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpGetTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTemplateResponse) GoString() string {
	return s.String()
}

func (s *SddpGetTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpGetTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpGetTemplateResponse) GetBody() *SddpGetTemplateResponseBody {
	return s.Body
}

func (s *SddpGetTemplateResponse) SetHeaders(v map[string]*string) *SddpGetTemplateResponse {
	s.Headers = v
	return s
}

func (s *SddpGetTemplateResponse) SetStatusCode(v int32) *SddpGetTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpGetTemplateResponse) SetBody(v *SddpGetTemplateResponseBody) *SddpGetTemplateResponse {
	s.Body = v
	return s
}

func (s *SddpGetTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
