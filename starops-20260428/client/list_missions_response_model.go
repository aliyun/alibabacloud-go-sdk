// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMissionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMissionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMissionsResponse
	GetStatusCode() *int32
	SetBody(v *ListMissionsResponseBody) *ListMissionsResponse
	GetBody() *ListMissionsResponseBody
}

type ListMissionsResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMissionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMissionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMissionsResponse) GoString() string {
	return s.String()
}

func (s *ListMissionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMissionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMissionsResponse) GetBody() *ListMissionsResponseBody {
	return s.Body
}

func (s *ListMissionsResponse) SetHeaders(v map[string]*string) *ListMissionsResponse {
	s.Headers = v
	return s
}

func (s *ListMissionsResponse) SetStatusCode(v int32) *ListMissionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMissionsResponse) SetBody(v *ListMissionsResponseBody) *ListMissionsResponse {
	s.Body = v
	return s
}

func (s *ListMissionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
