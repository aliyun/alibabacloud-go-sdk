// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceFeedbackResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *IntelligenceFeedbackResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *IntelligenceFeedbackResponse
	GetStatusCode() *int32
	SetBody(v *IntelligenceFeedbackResponseBody) *IntelligenceFeedbackResponse
	GetBody() *IntelligenceFeedbackResponseBody
}

type IntelligenceFeedbackResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *IntelligenceFeedbackResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s IntelligenceFeedbackResponse) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceFeedbackResponse) GoString() string {
	return s.String()
}

func (s *IntelligenceFeedbackResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *IntelligenceFeedbackResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *IntelligenceFeedbackResponse) GetBody() *IntelligenceFeedbackResponseBody {
	return s.Body
}

func (s *IntelligenceFeedbackResponse) SetHeaders(v map[string]*string) *IntelligenceFeedbackResponse {
	s.Headers = v
	return s
}

func (s *IntelligenceFeedbackResponse) SetStatusCode(v int32) *IntelligenceFeedbackResponse {
	s.StatusCode = &v
	return s
}

func (s *IntelligenceFeedbackResponse) SetBody(v *IntelligenceFeedbackResponseBody) *IntelligenceFeedbackResponse {
	s.Body = v
	return s
}

func (s *IntelligenceFeedbackResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
