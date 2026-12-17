// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitFeedbackResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitFeedbackResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitFeedbackResponse
	GetStatusCode() *int32
	SetBody(v *SubmitFeedbackResponseBody) *SubmitFeedbackResponse
	GetBody() *SubmitFeedbackResponseBody
}

type SubmitFeedbackResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitFeedbackResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitFeedbackResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitFeedbackResponse) GoString() string {
	return s.String()
}

func (s *SubmitFeedbackResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitFeedbackResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitFeedbackResponse) GetBody() *SubmitFeedbackResponseBody {
	return s.Body
}

func (s *SubmitFeedbackResponse) SetHeaders(v map[string]*string) *SubmitFeedbackResponse {
	s.Headers = v
	return s
}

func (s *SubmitFeedbackResponse) SetStatusCode(v int32) *SubmitFeedbackResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitFeedbackResponse) SetBody(v *SubmitFeedbackResponseBody) *SubmitFeedbackResponse {
	s.Body = v
	return s
}

func (s *SubmitFeedbackResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
