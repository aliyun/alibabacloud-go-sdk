// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestingTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTestingTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTestingTaskResponse
	GetStatusCode() *int32
	SetBody(v *GetTestingTaskResponseBody) *GetTestingTaskResponse
	GetBody() *GetTestingTaskResponseBody
}

type GetTestingTaskResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTestingTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTestingTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTestingTaskResponse) GoString() string {
	return s.String()
}

func (s *GetTestingTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTestingTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTestingTaskResponse) GetBody() *GetTestingTaskResponseBody {
	return s.Body
}

func (s *GetTestingTaskResponse) SetHeaders(v map[string]*string) *GetTestingTaskResponse {
	s.Headers = v
	return s
}

func (s *GetTestingTaskResponse) SetStatusCode(v int32) *GetTestingTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTestingTaskResponse) SetBody(v *GetTestingTaskResponseBody) *GetTestingTaskResponse {
	s.Body = v
	return s
}

func (s *GetTestingTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
