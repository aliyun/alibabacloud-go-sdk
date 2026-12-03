// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloseFeedbackIssueResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CloseFeedbackIssueResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CloseFeedbackIssueResponse
	GetStatusCode() *int32
	SetBody(v *CloseFeedbackIssueResponseBody) *CloseFeedbackIssueResponse
	GetBody() *CloseFeedbackIssueResponseBody
}

type CloseFeedbackIssueResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CloseFeedbackIssueResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CloseFeedbackIssueResponse) String() string {
	return dara.Prettify(s)
}

func (s CloseFeedbackIssueResponse) GoString() string {
	return s.String()
}

func (s *CloseFeedbackIssueResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CloseFeedbackIssueResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CloseFeedbackIssueResponse) GetBody() *CloseFeedbackIssueResponseBody {
	return s.Body
}

func (s *CloseFeedbackIssueResponse) SetHeaders(v map[string]*string) *CloseFeedbackIssueResponse {
	s.Headers = v
	return s
}

func (s *CloseFeedbackIssueResponse) SetStatusCode(v int32) *CloseFeedbackIssueResponse {
	s.StatusCode = &v
	return s
}

func (s *CloseFeedbackIssueResponse) SetBody(v *CloseFeedbackIssueResponseBody) *CloseFeedbackIssueResponse {
	s.Body = v
	return s
}

func (s *CloseFeedbackIssueResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
