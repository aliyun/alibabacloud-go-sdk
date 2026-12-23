// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSessionScanTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSessionScanTaskResponse
	GetStatusCode() *int32
	SetBody(v *GetSessionScanTaskResponseBody) *GetSessionScanTaskResponse
	GetBody() *GetSessionScanTaskResponseBody
}

type GetSessionScanTaskResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSessionScanTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSessionScanTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponse) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSessionScanTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSessionScanTaskResponse) GetBody() *GetSessionScanTaskResponseBody {
	return s.Body
}

func (s *GetSessionScanTaskResponse) SetHeaders(v map[string]*string) *GetSessionScanTaskResponse {
	s.Headers = v
	return s
}

func (s *GetSessionScanTaskResponse) SetStatusCode(v int32) *GetSessionScanTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSessionScanTaskResponse) SetBody(v *GetSessionScanTaskResponseBody) *GetSessionScanTaskResponse {
	s.Body = v
	return s
}

func (s *GetSessionScanTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
