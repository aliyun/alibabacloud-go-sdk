// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearCategoryMountedTablesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ClearCategoryMountedTablesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ClearCategoryMountedTablesResponse
	GetStatusCode() *int32
	SetBody(v *ClearCategoryMountedTablesResponseBody) *ClearCategoryMountedTablesResponse
	GetBody() *ClearCategoryMountedTablesResponseBody
}

type ClearCategoryMountedTablesResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ClearCategoryMountedTablesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ClearCategoryMountedTablesResponse) String() string {
	return dara.Prettify(s)
}

func (s ClearCategoryMountedTablesResponse) GoString() string {
	return s.String()
}

func (s *ClearCategoryMountedTablesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ClearCategoryMountedTablesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ClearCategoryMountedTablesResponse) GetBody() *ClearCategoryMountedTablesResponseBody {
	return s.Body
}

func (s *ClearCategoryMountedTablesResponse) SetHeaders(v map[string]*string) *ClearCategoryMountedTablesResponse {
	s.Headers = v
	return s
}

func (s *ClearCategoryMountedTablesResponse) SetStatusCode(v int32) *ClearCategoryMountedTablesResponse {
	s.StatusCode = &v
	return s
}

func (s *ClearCategoryMountedTablesResponse) SetBody(v *ClearCategoryMountedTablesResponseBody) *ClearCategoryMountedTablesResponse {
	s.Body = v
	return s
}

func (s *ClearCategoryMountedTablesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
