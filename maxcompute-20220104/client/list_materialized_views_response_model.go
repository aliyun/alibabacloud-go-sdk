// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMaterializedViewsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMaterializedViewsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMaterializedViewsResponse
	GetStatusCode() *int32
	SetBody(v *ListMaterializedViewsResponseBody) *ListMaterializedViewsResponse
	GetBody() *ListMaterializedViewsResponseBody
}

type ListMaterializedViewsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMaterializedViewsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMaterializedViewsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewsResponse) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMaterializedViewsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMaterializedViewsResponse) GetBody() *ListMaterializedViewsResponseBody {
	return s.Body
}

func (s *ListMaterializedViewsResponse) SetHeaders(v map[string]*string) *ListMaterializedViewsResponse {
	s.Headers = v
	return s
}

func (s *ListMaterializedViewsResponse) SetStatusCode(v int32) *ListMaterializedViewsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMaterializedViewsResponse) SetBody(v *ListMaterializedViewsResponseBody) *ListMaterializedViewsResponse {
	s.Body = v
	return s
}

func (s *ListMaterializedViewsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
