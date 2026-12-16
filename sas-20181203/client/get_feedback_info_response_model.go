// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFeedbackInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFeedbackInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFeedbackInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetFeedbackInfoResponseBody) *GetFeedbackInfoResponse
	GetBody() *GetFeedbackInfoResponseBody
}

type GetFeedbackInfoResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFeedbackInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFeedbackInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFeedbackInfoResponse) GoString() string {
	return s.String()
}

func (s *GetFeedbackInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFeedbackInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFeedbackInfoResponse) GetBody() *GetFeedbackInfoResponseBody {
	return s.Body
}

func (s *GetFeedbackInfoResponse) SetHeaders(v map[string]*string) *GetFeedbackInfoResponse {
	s.Headers = v
	return s
}

func (s *GetFeedbackInfoResponse) SetStatusCode(v int32) *GetFeedbackInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFeedbackInfoResponse) SetBody(v *GetFeedbackInfoResponseBody) *GetFeedbackInfoResponse {
	s.Body = v
	return s
}

func (s *GetFeedbackInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
