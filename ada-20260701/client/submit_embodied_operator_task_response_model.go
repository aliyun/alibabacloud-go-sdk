// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitEmbodiedOperatorTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitEmbodiedOperatorTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitEmbodiedOperatorTaskResponse
	GetStatusCode() *int32
	SetBody(v *SubmitEmbodiedOperatorTaskResponseBody) *SubmitEmbodiedOperatorTaskResponse
	GetBody() *SubmitEmbodiedOperatorTaskResponseBody
}

type SubmitEmbodiedOperatorTaskResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitEmbodiedOperatorTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitEmbodiedOperatorTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitEmbodiedOperatorTaskResponse) GoString() string {
	return s.String()
}

func (s *SubmitEmbodiedOperatorTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitEmbodiedOperatorTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitEmbodiedOperatorTaskResponse) GetBody() *SubmitEmbodiedOperatorTaskResponseBody {
	return s.Body
}

func (s *SubmitEmbodiedOperatorTaskResponse) SetHeaders(v map[string]*string) *SubmitEmbodiedOperatorTaskResponse {
	s.Headers = v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponse) SetStatusCode(v int32) *SubmitEmbodiedOperatorTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponse) SetBody(v *SubmitEmbodiedOperatorTaskResponseBody) *SubmitEmbodiedOperatorTaskResponse {
	s.Body = v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
