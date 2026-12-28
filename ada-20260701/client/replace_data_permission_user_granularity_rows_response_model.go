// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceDataPermissionUserGranularityRowsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ReplaceDataPermissionUserGranularityRowsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ReplaceDataPermissionUserGranularityRowsResponse
	GetStatusCode() *int32
	SetBody(v *ReplaceDataPermissionUserGranularityRowsResponseBody) *ReplaceDataPermissionUserGranularityRowsResponse
	GetBody() *ReplaceDataPermissionUserGranularityRowsResponseBody
}

type ReplaceDataPermissionUserGranularityRowsResponse struct {
	Headers    map[string]*string                                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ReplaceDataPermissionUserGranularityRowsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ReplaceDataPermissionUserGranularityRowsResponse) String() string {
	return dara.Prettify(s)
}

func (s ReplaceDataPermissionUserGranularityRowsResponse) GoString() string {
	return s.String()
}

func (s *ReplaceDataPermissionUserGranularityRowsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ReplaceDataPermissionUserGranularityRowsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ReplaceDataPermissionUserGranularityRowsResponse) GetBody() *ReplaceDataPermissionUserGranularityRowsResponseBody {
	return s.Body
}

func (s *ReplaceDataPermissionUserGranularityRowsResponse) SetHeaders(v map[string]*string) *ReplaceDataPermissionUserGranularityRowsResponse {
	s.Headers = v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponse) SetStatusCode(v int32) *ReplaceDataPermissionUserGranularityRowsResponse {
	s.StatusCode = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponse) SetBody(v *ReplaceDataPermissionUserGranularityRowsResponseBody) *ReplaceDataPermissionUserGranularityRowsResponse {
	s.Body = v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
