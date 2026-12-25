// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkFlowNodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateWorkFlowNodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateWorkFlowNodeResponse
	GetStatusCode() *int32
	SetBody(v *CreateWorkFlowNodeResponseBody) *CreateWorkFlowNodeResponse
	GetBody() *CreateWorkFlowNodeResponseBody
}

type CreateWorkFlowNodeResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateWorkFlowNodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateWorkFlowNodeResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkFlowNodeResponse) GoString() string {
	return s.String()
}

func (s *CreateWorkFlowNodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateWorkFlowNodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateWorkFlowNodeResponse) GetBody() *CreateWorkFlowNodeResponseBody {
	return s.Body
}

func (s *CreateWorkFlowNodeResponse) SetHeaders(v map[string]*string) *CreateWorkFlowNodeResponse {
	s.Headers = v
	return s
}

func (s *CreateWorkFlowNodeResponse) SetStatusCode(v int32) *CreateWorkFlowNodeResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateWorkFlowNodeResponse) SetBody(v *CreateWorkFlowNodeResponseBody) *CreateWorkFlowNodeResponse {
	s.Body = v
	return s
}

func (s *CreateWorkFlowNodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
