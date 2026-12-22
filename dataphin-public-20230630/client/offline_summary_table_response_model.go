// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineSummaryTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OfflineSummaryTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OfflineSummaryTableResponse
	GetStatusCode() *int32
	SetBody(v *OfflineSummaryTableResponseBody) *OfflineSummaryTableResponse
	GetBody() *OfflineSummaryTableResponseBody
}

type OfflineSummaryTableResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OfflineSummaryTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OfflineSummaryTableResponse) String() string {
	return dara.Prettify(s)
}

func (s OfflineSummaryTableResponse) GoString() string {
	return s.String()
}

func (s *OfflineSummaryTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OfflineSummaryTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OfflineSummaryTableResponse) GetBody() *OfflineSummaryTableResponseBody {
	return s.Body
}

func (s *OfflineSummaryTableResponse) SetHeaders(v map[string]*string) *OfflineSummaryTableResponse {
	s.Headers = v
	return s
}

func (s *OfflineSummaryTableResponse) SetStatusCode(v int32) *OfflineSummaryTableResponse {
	s.StatusCode = &v
	return s
}

func (s *OfflineSummaryTableResponse) SetBody(v *OfflineSummaryTableResponseBody) *OfflineSummaryTableResponse {
	s.Body = v
	return s
}

func (s *OfflineSummaryTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
