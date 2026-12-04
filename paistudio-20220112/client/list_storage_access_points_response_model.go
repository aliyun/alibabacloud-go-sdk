// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStorageAccessPointsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListStorageAccessPointsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListStorageAccessPointsResponse
	GetStatusCode() *int32
	SetBody(v *ListStorageAccessPointsResponseBody) *ListStorageAccessPointsResponse
	GetBody() *ListStorageAccessPointsResponseBody
}

type ListStorageAccessPointsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListStorageAccessPointsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListStorageAccessPointsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListStorageAccessPointsResponse) GoString() string {
	return s.String()
}

func (s *ListStorageAccessPointsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListStorageAccessPointsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListStorageAccessPointsResponse) GetBody() *ListStorageAccessPointsResponseBody {
	return s.Body
}

func (s *ListStorageAccessPointsResponse) SetHeaders(v map[string]*string) *ListStorageAccessPointsResponse {
	s.Headers = v
	return s
}

func (s *ListStorageAccessPointsResponse) SetStatusCode(v int32) *ListStorageAccessPointsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListStorageAccessPointsResponse) SetBody(v *ListStorageAccessPointsResponseBody) *ListStorageAccessPointsResponse {
	s.Body = v
	return s
}

func (s *ListStorageAccessPointsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
