// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSummaryTablesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSummaryTablesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSummaryTablesResponse
	GetStatusCode() *int32
	SetBody(v *ListSummaryTablesResponseBody) *ListSummaryTablesResponse
	GetBody() *ListSummaryTablesResponseBody
}

type ListSummaryTablesResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSummaryTablesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSummaryTablesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSummaryTablesResponse) GoString() string {
	return s.String()
}

func (s *ListSummaryTablesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSummaryTablesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSummaryTablesResponse) GetBody() *ListSummaryTablesResponseBody {
	return s.Body
}

func (s *ListSummaryTablesResponse) SetHeaders(v map[string]*string) *ListSummaryTablesResponse {
	s.Headers = v
	return s
}

func (s *ListSummaryTablesResponse) SetStatusCode(v int32) *ListSummaryTablesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSummaryTablesResponse) SetBody(v *ListSummaryTablesResponseBody) *ListSummaryTablesResponse {
	s.Body = v
	return s
}

func (s *ListSummaryTablesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
