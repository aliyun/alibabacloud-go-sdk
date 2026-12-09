// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConsumeDetailSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListConsumeDetailSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListConsumeDetailSummaryResponse
	GetStatusCode() *int32
	SetBody(v *ListConsumeDetailSummaryResponseBody) *ListConsumeDetailSummaryResponse
	GetBody() *ListConsumeDetailSummaryResponseBody
}

type ListConsumeDetailSummaryResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListConsumeDetailSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListConsumeDetailSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryResponse) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListConsumeDetailSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListConsumeDetailSummaryResponse) GetBody() *ListConsumeDetailSummaryResponseBody {
	return s.Body
}

func (s *ListConsumeDetailSummaryResponse) SetHeaders(v map[string]*string) *ListConsumeDetailSummaryResponse {
	s.Headers = v
	return s
}

func (s *ListConsumeDetailSummaryResponse) SetStatusCode(v int32) *ListConsumeDetailSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *ListConsumeDetailSummaryResponse) SetBody(v *ListConsumeDetailSummaryResponseBody) *ListConsumeDetailSummaryResponse {
	s.Body = v
	return s
}

func (s *ListConsumeDetailSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
