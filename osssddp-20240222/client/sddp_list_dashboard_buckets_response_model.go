// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListDashboardBucketsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpListDashboardBucketsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpListDashboardBucketsResponse
	GetStatusCode() *int32
	SetBody(v *SddpListDashboardBucketsResponseBody) *SddpListDashboardBucketsResponse
	GetBody() *SddpListDashboardBucketsResponseBody
}

type SddpListDashboardBucketsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpListDashboardBucketsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpListDashboardBucketsResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpListDashboardBucketsResponse) GoString() string {
	return s.String()
}

func (s *SddpListDashboardBucketsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpListDashboardBucketsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpListDashboardBucketsResponse) GetBody() *SddpListDashboardBucketsResponseBody {
	return s.Body
}

func (s *SddpListDashboardBucketsResponse) SetHeaders(v map[string]*string) *SddpListDashboardBucketsResponse {
	s.Headers = v
	return s
}

func (s *SddpListDashboardBucketsResponse) SetStatusCode(v int32) *SddpListDashboardBucketsResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpListDashboardBucketsResponse) SetBody(v *SddpListDashboardBucketsResponseBody) *SddpListDashboardBucketsResponse {
	s.Body = v
	return s
}

func (s *SddpListDashboardBucketsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
