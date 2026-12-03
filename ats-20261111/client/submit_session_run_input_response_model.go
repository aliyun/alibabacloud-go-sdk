// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSessionRunInputResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitSessionRunInputResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitSessionRunInputResponse
	GetStatusCode() *int32
	SetBody(v *SubmitSessionRunInputResponseBody) *SubmitSessionRunInputResponse
	GetBody() *SubmitSessionRunInputResponseBody
}

type SubmitSessionRunInputResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitSessionRunInputResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitSessionRunInputResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitSessionRunInputResponse) GoString() string {
	return s.String()
}

func (s *SubmitSessionRunInputResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitSessionRunInputResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitSessionRunInputResponse) GetBody() *SubmitSessionRunInputResponseBody {
	return s.Body
}

func (s *SubmitSessionRunInputResponse) SetHeaders(v map[string]*string) *SubmitSessionRunInputResponse {
	s.Headers = v
	return s
}

func (s *SubmitSessionRunInputResponse) SetStatusCode(v int32) *SubmitSessionRunInputResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitSessionRunInputResponse) SetBody(v *SubmitSessionRunInputResponseBody) *SubmitSessionRunInputResponse {
	s.Body = v
	return s
}

func (s *SubmitSessionRunInputResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
