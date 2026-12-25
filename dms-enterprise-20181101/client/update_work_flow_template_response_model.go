// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkFlowTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateWorkFlowTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateWorkFlowTemplateResponse
	GetStatusCode() *int32
	SetBody(v *UpdateWorkFlowTemplateResponseBody) *UpdateWorkFlowTemplateResponse
	GetBody() *UpdateWorkFlowTemplateResponseBody
}

type UpdateWorkFlowTemplateResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateWorkFlowTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateWorkFlowTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkFlowTemplateResponse) GoString() string {
	return s.String()
}

func (s *UpdateWorkFlowTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateWorkFlowTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateWorkFlowTemplateResponse) GetBody() *UpdateWorkFlowTemplateResponseBody {
	return s.Body
}

func (s *UpdateWorkFlowTemplateResponse) SetHeaders(v map[string]*string) *UpdateWorkFlowTemplateResponse {
	s.Headers = v
	return s
}

func (s *UpdateWorkFlowTemplateResponse) SetStatusCode(v int32) *UpdateWorkFlowTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateWorkFlowTemplateResponse) SetBody(v *UpdateWorkFlowTemplateResponseBody) *UpdateWorkFlowTemplateResponse {
	s.Body = v
	return s
}

func (s *UpdateWorkFlowTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
