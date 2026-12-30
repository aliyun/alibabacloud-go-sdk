// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOperatorTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetOperatorTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetOperatorTaskResponse
	GetStatusCode() *int32
	SetBody(v *GetOperatorTaskResponseBody) *GetOperatorTaskResponse
	GetBody() *GetOperatorTaskResponseBody
}

type GetOperatorTaskResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetOperatorTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetOperatorTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GetOperatorTaskResponse) GoString() string {
	return s.String()
}

func (s *GetOperatorTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetOperatorTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetOperatorTaskResponse) GetBody() *GetOperatorTaskResponseBody {
	return s.Body
}

func (s *GetOperatorTaskResponse) SetHeaders(v map[string]*string) *GetOperatorTaskResponse {
	s.Headers = v
	return s
}

func (s *GetOperatorTaskResponse) SetStatusCode(v int32) *GetOperatorTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetOperatorTaskResponse) SetBody(v *GetOperatorTaskResponseBody) *GetOperatorTaskResponse {
	s.Body = v
	return s
}

func (s *GetOperatorTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
