// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataPermissionGranularityRowsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDataPermissionGranularityRowsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDataPermissionGranularityRowsResponse
	GetStatusCode() *int32
	SetBody(v *ListDataPermissionGranularityRowsResponseBody) *ListDataPermissionGranularityRowsResponse
	GetBody() *ListDataPermissionGranularityRowsResponseBody
}

type ListDataPermissionGranularityRowsResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDataPermissionGranularityRowsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDataPermissionGranularityRowsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionGranularityRowsResponse) GoString() string {
	return s.String()
}

func (s *ListDataPermissionGranularityRowsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDataPermissionGranularityRowsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDataPermissionGranularityRowsResponse) GetBody() *ListDataPermissionGranularityRowsResponseBody {
	return s.Body
}

func (s *ListDataPermissionGranularityRowsResponse) SetHeaders(v map[string]*string) *ListDataPermissionGranularityRowsResponse {
	s.Headers = v
	return s
}

func (s *ListDataPermissionGranularityRowsResponse) SetStatusCode(v int32) *ListDataPermissionGranularityRowsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponse) SetBody(v *ListDataPermissionGranularityRowsResponseBody) *ListDataPermissionGranularityRowsResponse {
	s.Body = v
	return s
}

func (s *ListDataPermissionGranularityRowsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
