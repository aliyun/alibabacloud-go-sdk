// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedCollectorsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListManagedCollectorsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListManagedCollectorsResponse
	GetStatusCode() *int32
	SetBody(v *ListManagedCollectorsResponseBody) *ListManagedCollectorsResponse
	GetBody() *ListManagedCollectorsResponseBody
}

type ListManagedCollectorsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListManagedCollectorsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListManagedCollectorsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponse) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListManagedCollectorsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListManagedCollectorsResponse) GetBody() *ListManagedCollectorsResponseBody {
	return s.Body
}

func (s *ListManagedCollectorsResponse) SetHeaders(v map[string]*string) *ListManagedCollectorsResponse {
	s.Headers = v
	return s
}

func (s *ListManagedCollectorsResponse) SetStatusCode(v int32) *ListManagedCollectorsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListManagedCollectorsResponse) SetBody(v *ListManagedCollectorsResponseBody) *ListManagedCollectorsResponse {
	s.Body = v
	return s
}

func (s *ListManagedCollectorsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
