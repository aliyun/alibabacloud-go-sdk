// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanExecutionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSessionScanExecutionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSessionScanExecutionResponse
	GetStatusCode() *int32
	SetBody(v *GetSessionScanExecutionResponseBody) *GetSessionScanExecutionResponse
	GetBody() *GetSessionScanExecutionResponseBody
}

type GetSessionScanExecutionResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSessionScanExecutionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSessionScanExecutionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanExecutionResponse) GoString() string {
	return s.String()
}

func (s *GetSessionScanExecutionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSessionScanExecutionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSessionScanExecutionResponse) GetBody() *GetSessionScanExecutionResponseBody {
	return s.Body
}

func (s *GetSessionScanExecutionResponse) SetHeaders(v map[string]*string) *GetSessionScanExecutionResponse {
	s.Headers = v
	return s
}

func (s *GetSessionScanExecutionResponse) SetStatusCode(v int32) *GetSessionScanExecutionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSessionScanExecutionResponse) SetBody(v *GetSessionScanExecutionResponseBody) *GetSessionScanExecutionResponse {
	s.Body = v
	return s
}

func (s *GetSessionScanExecutionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
