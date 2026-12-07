// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitWorkflowNodeMessageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitWorkflowNodeMessageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitWorkflowNodeMessageResponse
	GetStatusCode() *int32
	SetBody(v *SubmitWorkflowNodeMessageResponseBody) *SubmitWorkflowNodeMessageResponse
	GetBody() *SubmitWorkflowNodeMessageResponseBody
}

type SubmitWorkflowNodeMessageResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitWorkflowNodeMessageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitWorkflowNodeMessageResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitWorkflowNodeMessageResponse) GoString() string {
	return s.String()
}

func (s *SubmitWorkflowNodeMessageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitWorkflowNodeMessageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitWorkflowNodeMessageResponse) GetBody() *SubmitWorkflowNodeMessageResponseBody {
	return s.Body
}

func (s *SubmitWorkflowNodeMessageResponse) SetHeaders(v map[string]*string) *SubmitWorkflowNodeMessageResponse {
	s.Headers = v
	return s
}

func (s *SubmitWorkflowNodeMessageResponse) SetStatusCode(v int32) *SubmitWorkflowNodeMessageResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponse) SetBody(v *SubmitWorkflowNodeMessageResponseBody) *SubmitWorkflowNodeMessageResponse {
	s.Body = v
	return s
}

func (s *SubmitWorkflowNodeMessageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
