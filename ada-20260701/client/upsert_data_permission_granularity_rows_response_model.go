// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpsertDataPermissionGranularityRowsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpsertDataPermissionGranularityRowsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpsertDataPermissionGranularityRowsResponse
	GetStatusCode() *int32
	SetBody(v *UpsertDataPermissionGranularityRowsResponseBody) *UpsertDataPermissionGranularityRowsResponse
	GetBody() *UpsertDataPermissionGranularityRowsResponseBody
}

type UpsertDataPermissionGranularityRowsResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpsertDataPermissionGranularityRowsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpsertDataPermissionGranularityRowsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpsertDataPermissionGranularityRowsResponse) GoString() string {
	return s.String()
}

func (s *UpsertDataPermissionGranularityRowsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpsertDataPermissionGranularityRowsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpsertDataPermissionGranularityRowsResponse) GetBody() *UpsertDataPermissionGranularityRowsResponseBody {
	return s.Body
}

func (s *UpsertDataPermissionGranularityRowsResponse) SetHeaders(v map[string]*string) *UpsertDataPermissionGranularityRowsResponse {
	s.Headers = v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponse) SetStatusCode(v int32) *UpsertDataPermissionGranularityRowsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponse) SetBody(v *UpsertDataPermissionGranularityRowsResponseBody) *UpsertDataPermissionGranularityRowsResponse {
	s.Body = v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
