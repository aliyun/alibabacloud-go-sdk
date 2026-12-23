// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSessionScanTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSessionScanTaskResponse
	GetStatusCode() *int32
	SetBody(v *CreateSessionScanTaskResponseBody) *CreateSessionScanTaskResponse
	GetBody() *CreateSessionScanTaskResponseBody
}

type CreateSessionScanTaskResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSessionScanTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSessionScanTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSessionScanTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSessionScanTaskResponse) GetBody() *CreateSessionScanTaskResponseBody {
	return s.Body
}

func (s *CreateSessionScanTaskResponse) SetHeaders(v map[string]*string) *CreateSessionScanTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateSessionScanTaskResponse) SetStatusCode(v int32) *CreateSessionScanTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSessionScanTaskResponse) SetBody(v *CreateSessionScanTaskResponseBody) *CreateSessionScanTaskResponse {
	s.Body = v
	return s
}

func (s *CreateSessionScanTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
