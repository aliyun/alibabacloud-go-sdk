// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDataPermissionGranularityRowsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDataPermissionGranularityRowsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDataPermissionGranularityRowsResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDataPermissionGranularityRowsResponseBody) *DeleteDataPermissionGranularityRowsResponse
	GetBody() *DeleteDataPermissionGranularityRowsResponseBody
}

type DeleteDataPermissionGranularityRowsResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDataPermissionGranularityRowsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDataPermissionGranularityRowsResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataPermissionGranularityRowsResponse) GoString() string {
	return s.String()
}

func (s *DeleteDataPermissionGranularityRowsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDataPermissionGranularityRowsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDataPermissionGranularityRowsResponse) GetBody() *DeleteDataPermissionGranularityRowsResponseBody {
	return s.Body
}

func (s *DeleteDataPermissionGranularityRowsResponse) SetHeaders(v map[string]*string) *DeleteDataPermissionGranularityRowsResponse {
	s.Headers = v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponse) SetStatusCode(v int32) *DeleteDataPermissionGranularityRowsResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponse) SetBody(v *DeleteDataPermissionGranularityRowsResponseBody) *DeleteDataPermissionGranularityRowsResponse {
	s.Body = v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
