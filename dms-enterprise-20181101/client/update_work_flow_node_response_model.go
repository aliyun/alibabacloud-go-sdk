// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkFlowNodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateWorkFlowNodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateWorkFlowNodeResponse
	GetStatusCode() *int32
	SetBody(v *UpdateWorkFlowNodeResponseBody) *UpdateWorkFlowNodeResponse
	GetBody() *UpdateWorkFlowNodeResponseBody
}

type UpdateWorkFlowNodeResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateWorkFlowNodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateWorkFlowNodeResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkFlowNodeResponse) GoString() string {
	return s.String()
}

func (s *UpdateWorkFlowNodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateWorkFlowNodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateWorkFlowNodeResponse) GetBody() *UpdateWorkFlowNodeResponseBody {
	return s.Body
}

func (s *UpdateWorkFlowNodeResponse) SetHeaders(v map[string]*string) *UpdateWorkFlowNodeResponse {
	s.Headers = v
	return s
}

func (s *UpdateWorkFlowNodeResponse) SetStatusCode(v int32) *UpdateWorkFlowNodeResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateWorkFlowNodeResponse) SetBody(v *UpdateWorkFlowNodeResponseBody) *UpdateWorkFlowNodeResponse {
	s.Body = v
	return s
}

func (s *UpdateWorkFlowNodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
