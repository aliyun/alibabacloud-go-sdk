// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopLatestJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StopLatestJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StopLatestJobResponse
	GetStatusCode() *int32
	SetBody(v *StopLatestJobResponseBody) *StopLatestJobResponse
	GetBody() *StopLatestJobResponseBody
}

type StopLatestJobResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StopLatestJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopLatestJobResponse) String() string {
	return dara.Prettify(s)
}

func (s StopLatestJobResponse) GoString() string {
	return s.String()
}

func (s *StopLatestJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StopLatestJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StopLatestJobResponse) GetBody() *StopLatestJobResponseBody {
	return s.Body
}

func (s *StopLatestJobResponse) SetHeaders(v map[string]*string) *StopLatestJobResponse {
	s.Headers = v
	return s
}

func (s *StopLatestJobResponse) SetStatusCode(v int32) *StopLatestJobResponse {
	s.StatusCode = &v
	return s
}

func (s *StopLatestJobResponse) SetBody(v *StopLatestJobResponseBody) *StopLatestJobResponse {
	s.Body = v
	return s
}

func (s *StopLatestJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
