// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadInstancesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUploadInstancesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUploadInstancesResponse
	GetStatusCode() *int32
	SetBody(v *ListUploadInstancesResponseBody) *ListUploadInstancesResponse
	GetBody() *ListUploadInstancesResponseBody
}

type ListUploadInstancesResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUploadInstancesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUploadInstancesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstancesResponse) GoString() string {
	return s.String()
}

func (s *ListUploadInstancesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUploadInstancesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUploadInstancesResponse) GetBody() *ListUploadInstancesResponseBody {
	return s.Body
}

func (s *ListUploadInstancesResponse) SetHeaders(v map[string]*string) *ListUploadInstancesResponse {
	s.Headers = v
	return s
}

func (s *ListUploadInstancesResponse) SetStatusCode(v int32) *ListUploadInstancesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUploadInstancesResponse) SetBody(v *ListUploadInstancesResponseBody) *ListUploadInstancesResponse {
	s.Body = v
	return s
}

func (s *ListUploadInstancesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
