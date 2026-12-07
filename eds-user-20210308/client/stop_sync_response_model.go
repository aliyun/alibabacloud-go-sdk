// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StopSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StopSyncResponse
	GetStatusCode() *int32
	SetBody(v *StopSyncResponseBody) *StopSyncResponse
	GetBody() *StopSyncResponseBody
}

type StopSyncResponse struct {
	Headers    map[string]*string    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StopSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s StopSyncResponse) GoString() string {
	return s.String()
}

func (s *StopSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StopSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StopSyncResponse) GetBody() *StopSyncResponseBody {
	return s.Body
}

func (s *StopSyncResponse) SetHeaders(v map[string]*string) *StopSyncResponse {
	s.Headers = v
	return s
}

func (s *StopSyncResponse) SetStatusCode(v int32) *StopSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *StopSyncResponse) SetBody(v *StopSyncResponseBody) *StopSyncResponse {
	s.Body = v
	return s
}

func (s *StopSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
