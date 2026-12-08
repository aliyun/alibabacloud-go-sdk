// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAgentToolResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitAgentToolResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitAgentToolResultResponse
	GetStatusCode() *int32
	SetBody(v *SubmitAgentToolResultResponseBody) *SubmitAgentToolResultResponse
	GetBody() *SubmitAgentToolResultResponseBody
}

type SubmitAgentToolResultResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitAgentToolResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitAgentToolResultResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitAgentToolResultResponse) GoString() string {
	return s.String()
}

func (s *SubmitAgentToolResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitAgentToolResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitAgentToolResultResponse) GetBody() *SubmitAgentToolResultResponseBody {
	return s.Body
}

func (s *SubmitAgentToolResultResponse) SetHeaders(v map[string]*string) *SubmitAgentToolResultResponse {
	s.Headers = v
	return s
}

func (s *SubmitAgentToolResultResponse) SetStatusCode(v int32) *SubmitAgentToolResultResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitAgentToolResultResponse) SetBody(v *SubmitAgentToolResultResponseBody) *SubmitAgentToolResultResponse {
	s.Body = v
	return s
}

func (s *SubmitAgentToolResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
