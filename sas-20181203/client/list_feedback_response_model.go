// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeedbackResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListFeedbackResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListFeedbackResponse
	GetStatusCode() *int32
	SetBody(v *ListFeedbackResponseBody) *ListFeedbackResponse
	GetBody() *ListFeedbackResponseBody
}

type ListFeedbackResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListFeedbackResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListFeedbackResponse) String() string {
	return dara.Prettify(s)
}

func (s ListFeedbackResponse) GoString() string {
	return s.String()
}

func (s *ListFeedbackResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListFeedbackResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListFeedbackResponse) GetBody() *ListFeedbackResponseBody {
	return s.Body
}

func (s *ListFeedbackResponse) SetHeaders(v map[string]*string) *ListFeedbackResponse {
	s.Headers = v
	return s
}

func (s *ListFeedbackResponse) SetStatusCode(v int32) *ListFeedbackResponse {
	s.StatusCode = &v
	return s
}

func (s *ListFeedbackResponse) SetBody(v *ListFeedbackResponseBody) *ListFeedbackResponse {
	s.Body = v
	return s
}

func (s *ListFeedbackResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
