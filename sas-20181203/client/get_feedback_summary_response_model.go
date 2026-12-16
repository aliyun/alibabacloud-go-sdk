// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFeedbackSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFeedbackSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFeedbackSummaryResponse
	GetStatusCode() *int32
	SetBody(v *GetFeedbackSummaryResponseBody) *GetFeedbackSummaryResponse
	GetBody() *GetFeedbackSummaryResponseBody
}

type GetFeedbackSummaryResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFeedbackSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFeedbackSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFeedbackSummaryResponse) GoString() string {
	return s.String()
}

func (s *GetFeedbackSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFeedbackSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFeedbackSummaryResponse) GetBody() *GetFeedbackSummaryResponseBody {
	return s.Body
}

func (s *GetFeedbackSummaryResponse) SetHeaders(v map[string]*string) *GetFeedbackSummaryResponse {
	s.Headers = v
	return s
}

func (s *GetFeedbackSummaryResponse) SetStatusCode(v int32) *GetFeedbackSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFeedbackSummaryResponse) SetBody(v *GetFeedbackSummaryResponseBody) *GetFeedbackSummaryResponse {
	s.Body = v
	return s
}

func (s *GetFeedbackSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
