// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLogicalTablesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListLogicalTablesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListLogicalTablesResponse
	GetStatusCode() *int32
	SetBody(v *ListLogicalTablesResponseBody) *ListLogicalTablesResponse
	GetBody() *ListLogicalTablesResponseBody
}

type ListLogicalTablesResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListLogicalTablesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListLogicalTablesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListLogicalTablesResponse) GoString() string {
	return s.String()
}

func (s *ListLogicalTablesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListLogicalTablesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListLogicalTablesResponse) GetBody() *ListLogicalTablesResponseBody {
	return s.Body
}

func (s *ListLogicalTablesResponse) SetHeaders(v map[string]*string) *ListLogicalTablesResponse {
	s.Headers = v
	return s
}

func (s *ListLogicalTablesResponse) SetStatusCode(v int32) *ListLogicalTablesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListLogicalTablesResponse) SetBody(v *ListLogicalTablesResponseBody) *ListLogicalTablesResponse {
	s.Body = v
	return s
}

func (s *ListLogicalTablesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
