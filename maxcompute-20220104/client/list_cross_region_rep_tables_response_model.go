// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossRegionRepTablesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCrossRegionRepTablesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCrossRegionRepTablesResponse
	GetStatusCode() *int32
	SetBody(v *ListCrossRegionRepTablesResponseBody) *ListCrossRegionRepTablesResponse
	GetBody() *ListCrossRegionRepTablesResponseBody
}

type ListCrossRegionRepTablesResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCrossRegionRepTablesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCrossRegionRepTablesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionRepTablesResponse) GoString() string {
	return s.String()
}

func (s *ListCrossRegionRepTablesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCrossRegionRepTablesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCrossRegionRepTablesResponse) GetBody() *ListCrossRegionRepTablesResponseBody {
	return s.Body
}

func (s *ListCrossRegionRepTablesResponse) SetHeaders(v map[string]*string) *ListCrossRegionRepTablesResponse {
	s.Headers = v
	return s
}

func (s *ListCrossRegionRepTablesResponse) SetStatusCode(v int32) *ListCrossRegionRepTablesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCrossRegionRepTablesResponse) SetBody(v *ListCrossRegionRepTablesResponseBody) *ListCrossRegionRepTablesResponse {
	s.Body = v
	return s
}

func (s *ListCrossRegionRepTablesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
