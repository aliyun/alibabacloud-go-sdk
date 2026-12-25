// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCategoryMountedTablesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCategoryMountedTablesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCategoryMountedTablesResponse
	GetStatusCode() *int32
	SetBody(v *ListCategoryMountedTablesResponseBody) *ListCategoryMountedTablesResponse
	GetBody() *ListCategoryMountedTablesResponseBody
}

type ListCategoryMountedTablesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCategoryMountedTablesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCategoryMountedTablesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCategoryMountedTablesResponse) GoString() string {
	return s.String()
}

func (s *ListCategoryMountedTablesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCategoryMountedTablesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCategoryMountedTablesResponse) GetBody() *ListCategoryMountedTablesResponseBody {
	return s.Body
}

func (s *ListCategoryMountedTablesResponse) SetHeaders(v map[string]*string) *ListCategoryMountedTablesResponse {
	s.Headers = v
	return s
}

func (s *ListCategoryMountedTablesResponse) SetStatusCode(v int32) *ListCategoryMountedTablesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCategoryMountedTablesResponse) SetBody(v *ListCategoryMountedTablesResponseBody) *ListCategoryMountedTablesResponse {
	s.Body = v
	return s
}

func (s *ListCategoryMountedTablesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
