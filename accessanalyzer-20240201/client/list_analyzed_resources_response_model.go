// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAnalyzedResourcesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAnalyzedResourcesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAnalyzedResourcesResponse
	GetStatusCode() *int32
	SetBody(v *ListAnalyzedResourcesResponseBody) *ListAnalyzedResourcesResponse
	GetBody() *ListAnalyzedResourcesResponseBody
}

type ListAnalyzedResourcesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAnalyzedResourcesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAnalyzedResourcesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzedResourcesResponse) GoString() string {
	return s.String()
}

func (s *ListAnalyzedResourcesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAnalyzedResourcesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAnalyzedResourcesResponse) GetBody() *ListAnalyzedResourcesResponseBody {
	return s.Body
}

func (s *ListAnalyzedResourcesResponse) SetHeaders(v map[string]*string) *ListAnalyzedResourcesResponse {
	s.Headers = v
	return s
}

func (s *ListAnalyzedResourcesResponse) SetStatusCode(v int32) *ListAnalyzedResourcesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAnalyzedResourcesResponse) SetBody(v *ListAnalyzedResourcesResponseBody) *ListAnalyzedResourcesResponse {
	s.Body = v
	return s
}

func (s *ListAnalyzedResourcesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
