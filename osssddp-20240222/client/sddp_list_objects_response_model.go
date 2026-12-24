// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListObjectsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpListObjectsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpListObjectsResponse
	GetStatusCode() *int32
	SetBody(v *SddpListObjectsResponseBody) *SddpListObjectsResponse
	GetBody() *SddpListObjectsResponseBody
}

type SddpListObjectsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpListObjectsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpListObjectsResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpListObjectsResponse) GoString() string {
	return s.String()
}

func (s *SddpListObjectsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpListObjectsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpListObjectsResponse) GetBody() *SddpListObjectsResponseBody {
	return s.Body
}

func (s *SddpListObjectsResponse) SetHeaders(v map[string]*string) *SddpListObjectsResponse {
	s.Headers = v
	return s
}

func (s *SddpListObjectsResponse) SetStatusCode(v int32) *SddpListObjectsResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpListObjectsResponse) SetBody(v *SddpListObjectsResponseBody) *SddpListObjectsResponse {
	s.Body = v
	return s
}

func (s *SddpListObjectsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
