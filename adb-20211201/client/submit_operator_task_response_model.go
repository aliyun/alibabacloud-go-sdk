// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitOperatorTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitOperatorTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitOperatorTaskResponse
	GetStatusCode() *int32
	SetBody(v *SubmitOperatorTaskResponseBody) *SubmitOperatorTaskResponse
	GetBody() *SubmitOperatorTaskResponseBody
}

type SubmitOperatorTaskResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitOperatorTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitOperatorTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitOperatorTaskResponse) GoString() string {
	return s.String()
}

func (s *SubmitOperatorTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitOperatorTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitOperatorTaskResponse) GetBody() *SubmitOperatorTaskResponseBody {
	return s.Body
}

func (s *SubmitOperatorTaskResponse) SetHeaders(v map[string]*string) *SubmitOperatorTaskResponse {
	s.Headers = v
	return s
}

func (s *SubmitOperatorTaskResponse) SetStatusCode(v int32) *SubmitOperatorTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitOperatorTaskResponse) SetBody(v *SubmitOperatorTaskResponseBody) *SubmitOperatorTaskResponse {
	s.Body = v
	return s
}

func (s *SubmitOperatorTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
