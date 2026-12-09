// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSplitDetailSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSplitDetailSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSplitDetailSummaryResponse
	GetStatusCode() *int32
	SetBody(v *ListSplitDetailSummaryResponseBody) *ListSplitDetailSummaryResponse
	GetBody() *ListSplitDetailSummaryResponseBody
}

type ListSplitDetailSummaryResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSplitDetailSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSplitDetailSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryResponse) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSplitDetailSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSplitDetailSummaryResponse) GetBody() *ListSplitDetailSummaryResponseBody {
	return s.Body
}

func (s *ListSplitDetailSummaryResponse) SetHeaders(v map[string]*string) *ListSplitDetailSummaryResponse {
	s.Headers = v
	return s
}

func (s *ListSplitDetailSummaryResponse) SetStatusCode(v int32) *ListSplitDetailSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSplitDetailSummaryResponse) SetBody(v *ListSplitDetailSummaryResponseBody) *ListSplitDetailSummaryResponse {
	s.Body = v
	return s
}

func (s *ListSplitDetailSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
