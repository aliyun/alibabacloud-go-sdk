// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCspmAiReportHistoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCspmAiReportHistoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCspmAiReportHistoryResponse
	GetStatusCode() *int32
	SetBody(v *ListCspmAiReportHistoryResponseBody) *ListCspmAiReportHistoryResponse
	GetBody() *ListCspmAiReportHistoryResponseBody
}

type ListCspmAiReportHistoryResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCspmAiReportHistoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCspmAiReportHistoryResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCspmAiReportHistoryResponse) GoString() string {
	return s.String()
}

func (s *ListCspmAiReportHistoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCspmAiReportHistoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCspmAiReportHistoryResponse) GetBody() *ListCspmAiReportHistoryResponseBody {
	return s.Body
}

func (s *ListCspmAiReportHistoryResponse) SetHeaders(v map[string]*string) *ListCspmAiReportHistoryResponse {
	s.Headers = v
	return s
}

func (s *ListCspmAiReportHistoryResponse) SetStatusCode(v int32) *ListCspmAiReportHistoryResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCspmAiReportHistoryResponse) SetBody(v *ListCspmAiReportHistoryResponseBody) *ListCspmAiReportHistoryResponse {
	s.Body = v
	return s
}

func (s *ListCspmAiReportHistoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
