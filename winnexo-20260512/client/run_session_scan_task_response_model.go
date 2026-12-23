// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunSessionScanTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RunSessionScanTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RunSessionScanTaskResponse
	GetStatusCode() *int32
	SetBody(v *RunSessionScanTaskResponseBody) *RunSessionScanTaskResponse
	GetBody() *RunSessionScanTaskResponseBody
}

type RunSessionScanTaskResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RunSessionScanTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RunSessionScanTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s RunSessionScanTaskResponse) GoString() string {
	return s.String()
}

func (s *RunSessionScanTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RunSessionScanTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RunSessionScanTaskResponse) GetBody() *RunSessionScanTaskResponseBody {
	return s.Body
}

func (s *RunSessionScanTaskResponse) SetHeaders(v map[string]*string) *RunSessionScanTaskResponse {
	s.Headers = v
	return s
}

func (s *RunSessionScanTaskResponse) SetStatusCode(v int32) *RunSessionScanTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *RunSessionScanTaskResponse) SetBody(v *RunSessionScanTaskResponseBody) *RunSessionScanTaskResponse {
	s.Body = v
	return s
}

func (s *RunSessionScanTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
