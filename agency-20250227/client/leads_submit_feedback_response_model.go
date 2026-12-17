// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsSubmitFeedbackResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *LeadsSubmitFeedbackResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *LeadsSubmitFeedbackResponse
	GetStatusCode() *int32
	SetBody(v *LeadsSubmitFeedbackResponseBody) *LeadsSubmitFeedbackResponse
	GetBody() *LeadsSubmitFeedbackResponseBody
}

type LeadsSubmitFeedbackResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *LeadsSubmitFeedbackResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s LeadsSubmitFeedbackResponse) String() string {
	return dara.Prettify(s)
}

func (s LeadsSubmitFeedbackResponse) GoString() string {
	return s.String()
}

func (s *LeadsSubmitFeedbackResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LeadsSubmitFeedbackResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *LeadsSubmitFeedbackResponse) GetBody() *LeadsSubmitFeedbackResponseBody {
	return s.Body
}

func (s *LeadsSubmitFeedbackResponse) SetHeaders(v map[string]*string) *LeadsSubmitFeedbackResponse {
	s.Headers = v
	return s
}

func (s *LeadsSubmitFeedbackResponse) SetStatusCode(v int32) *LeadsSubmitFeedbackResponse {
	s.StatusCode = &v
	return s
}

func (s *LeadsSubmitFeedbackResponse) SetBody(v *LeadsSubmitFeedbackResponseBody) *LeadsSubmitFeedbackResponse {
	s.Body = v
	return s
}

func (s *LeadsSubmitFeedbackResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
