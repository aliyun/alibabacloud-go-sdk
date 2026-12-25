// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkFlowTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateWorkFlowTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateWorkFlowTemplateResponse
	GetStatusCode() *int32
	SetBody(v *CreateWorkFlowTemplateResponseBody) *CreateWorkFlowTemplateResponse
	GetBody() *CreateWorkFlowTemplateResponseBody
}

type CreateWorkFlowTemplateResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateWorkFlowTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateWorkFlowTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkFlowTemplateResponse) GoString() string {
	return s.String()
}

func (s *CreateWorkFlowTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateWorkFlowTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateWorkFlowTemplateResponse) GetBody() *CreateWorkFlowTemplateResponseBody {
	return s.Body
}

func (s *CreateWorkFlowTemplateResponse) SetHeaders(v map[string]*string) *CreateWorkFlowTemplateResponse {
	s.Headers = v
	return s
}

func (s *CreateWorkFlowTemplateResponse) SetStatusCode(v int32) *CreateWorkFlowTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateWorkFlowTemplateResponse) SetBody(v *CreateWorkFlowTemplateResponseBody) *CreateWorkFlowTemplateResponse {
	s.Body = v
	return s
}

func (s *CreateWorkFlowTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
