// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopPostTransferLogToSlsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StopPostTransferLogToSlsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StopPostTransferLogToSlsResponse
	GetStatusCode() *int32
	SetBody(v *StopPostTransferLogToSlsResponseBody) *StopPostTransferLogToSlsResponse
	GetBody() *StopPostTransferLogToSlsResponseBody
}

type StopPostTransferLogToSlsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StopPostTransferLogToSlsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopPostTransferLogToSlsResponse) String() string {
	return dara.Prettify(s)
}

func (s StopPostTransferLogToSlsResponse) GoString() string {
	return s.String()
}

func (s *StopPostTransferLogToSlsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StopPostTransferLogToSlsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StopPostTransferLogToSlsResponse) GetBody() *StopPostTransferLogToSlsResponseBody {
	return s.Body
}

func (s *StopPostTransferLogToSlsResponse) SetHeaders(v map[string]*string) *StopPostTransferLogToSlsResponse {
	s.Headers = v
	return s
}

func (s *StopPostTransferLogToSlsResponse) SetStatusCode(v int32) *StopPostTransferLogToSlsResponse {
	s.StatusCode = &v
	return s
}

func (s *StopPostTransferLogToSlsResponse) SetBody(v *StopPostTransferLogToSlsResponseBody) *StopPostTransferLogToSlsResponse {
	s.Body = v
	return s
}

func (s *StopPostTransferLogToSlsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
