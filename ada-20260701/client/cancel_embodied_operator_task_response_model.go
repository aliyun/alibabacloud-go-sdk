// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelEmbodiedOperatorTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelEmbodiedOperatorTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelEmbodiedOperatorTaskResponse
	GetStatusCode() *int32
	SetBody(v *CancelEmbodiedOperatorTaskResponseBody) *CancelEmbodiedOperatorTaskResponse
	GetBody() *CancelEmbodiedOperatorTaskResponseBody
}

type CancelEmbodiedOperatorTaskResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelEmbodiedOperatorTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelEmbodiedOperatorTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelEmbodiedOperatorTaskResponse) GoString() string {
	return s.String()
}

func (s *CancelEmbodiedOperatorTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelEmbodiedOperatorTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelEmbodiedOperatorTaskResponse) GetBody() *CancelEmbodiedOperatorTaskResponseBody {
	return s.Body
}

func (s *CancelEmbodiedOperatorTaskResponse) SetHeaders(v map[string]*string) *CancelEmbodiedOperatorTaskResponse {
	s.Headers = v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponse) SetStatusCode(v int32) *CancelEmbodiedOperatorTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponse) SetBody(v *CancelEmbodiedOperatorTaskResponseBody) *CancelEmbodiedOperatorTaskResponse {
	s.Body = v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
