// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLatestJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLatestJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLatestJobResponse
	GetStatusCode() *int32
	SetBody(v *GetLatestJobResponseBody) *GetLatestJobResponse
	GetBody() *GetLatestJobResponseBody
}

type GetLatestJobResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLatestJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLatestJobResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLatestJobResponse) GoString() string {
	return s.String()
}

func (s *GetLatestJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLatestJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLatestJobResponse) GetBody() *GetLatestJobResponseBody {
	return s.Body
}

func (s *GetLatestJobResponse) SetHeaders(v map[string]*string) *GetLatestJobResponse {
	s.Headers = v
	return s
}

func (s *GetLatestJobResponse) SetStatusCode(v int32) *GetLatestJobResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLatestJobResponse) SetBody(v *GetLatestJobResponseBody) *GetLatestJobResponse {
	s.Body = v
	return s
}

func (s *GetLatestJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
