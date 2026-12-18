// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDiskPoolsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDiskPoolsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDiskPoolsResponse
	GetStatusCode() *int32
	SetBody(v *ListDiskPoolsResponseBody) *ListDiskPoolsResponse
	GetBody() *ListDiskPoolsResponseBody
}

type ListDiskPoolsResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDiskPoolsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDiskPoolsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDiskPoolsResponse) GoString() string {
	return s.String()
}

func (s *ListDiskPoolsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDiskPoolsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDiskPoolsResponse) GetBody() *ListDiskPoolsResponseBody {
	return s.Body
}

func (s *ListDiskPoolsResponse) SetHeaders(v map[string]*string) *ListDiskPoolsResponse {
	s.Headers = v
	return s
}

func (s *ListDiskPoolsResponse) SetStatusCode(v int32) *ListDiskPoolsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDiskPoolsResponse) SetBody(v *ListDiskPoolsResponseBody) *ListDiskPoolsResponse {
	s.Body = v
	return s
}

func (s *ListDiskPoolsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
