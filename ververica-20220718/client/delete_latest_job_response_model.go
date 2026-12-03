// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLatestJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteLatestJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteLatestJobResponse
	GetStatusCode() *int32
	SetBody(v *DeleteLatestJobResponseBody) *DeleteLatestJobResponse
	GetBody() *DeleteLatestJobResponseBody
}

type DeleteLatestJobResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteLatestJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteLatestJobResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteLatestJobResponse) GoString() string {
	return s.String()
}

func (s *DeleteLatestJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteLatestJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteLatestJobResponse) GetBody() *DeleteLatestJobResponseBody {
	return s.Body
}

func (s *DeleteLatestJobResponse) SetHeaders(v map[string]*string) *DeleteLatestJobResponse {
	s.Headers = v
	return s
}

func (s *DeleteLatestJobResponse) SetStatusCode(v int32) *DeleteLatestJobResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteLatestJobResponse) SetBody(v *DeleteLatestJobResponseBody) *DeleteLatestJobResponse {
	s.Body = v
	return s
}

func (s *DeleteLatestJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
