// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedCollectorRuntimeVersionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListManagedCollectorRuntimeVersionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListManagedCollectorRuntimeVersionsResponse
	GetStatusCode() *int32
	SetBody(v *ListManagedCollectorRuntimeVersionsResponseBody) *ListManagedCollectorRuntimeVersionsResponse
	GetBody() *ListManagedCollectorRuntimeVersionsResponseBody
}

type ListManagedCollectorRuntimeVersionsResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListManagedCollectorRuntimeVersionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListManagedCollectorRuntimeVersionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorRuntimeVersionsResponse) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorRuntimeVersionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListManagedCollectorRuntimeVersionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListManagedCollectorRuntimeVersionsResponse) GetBody() *ListManagedCollectorRuntimeVersionsResponseBody {
	return s.Body
}

func (s *ListManagedCollectorRuntimeVersionsResponse) SetHeaders(v map[string]*string) *ListManagedCollectorRuntimeVersionsResponse {
	s.Headers = v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponse) SetStatusCode(v int32) *ListManagedCollectorRuntimeVersionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponse) SetBody(v *ListManagedCollectorRuntimeVersionsResponseBody) *ListManagedCollectorRuntimeVersionsResponse {
	s.Body = v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
