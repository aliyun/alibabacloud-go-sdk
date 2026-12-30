// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelOperatorTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelOperatorTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelOperatorTaskResponse
	GetStatusCode() *int32
	SetBody(v *CancelOperatorTaskResponseBody) *CancelOperatorTaskResponse
	GetBody() *CancelOperatorTaskResponseBody
}

type CancelOperatorTaskResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelOperatorTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelOperatorTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelOperatorTaskResponse) GoString() string {
	return s.String()
}

func (s *CancelOperatorTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelOperatorTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelOperatorTaskResponse) GetBody() *CancelOperatorTaskResponseBody {
	return s.Body
}

func (s *CancelOperatorTaskResponse) SetHeaders(v map[string]*string) *CancelOperatorTaskResponse {
	s.Headers = v
	return s
}

func (s *CancelOperatorTaskResponse) SetStatusCode(v int32) *CancelOperatorTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelOperatorTaskResponse) SetBody(v *CancelOperatorTaskResponseBody) *CancelOperatorTaskResponse {
	s.Body = v
	return s
}

func (s *CancelOperatorTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
