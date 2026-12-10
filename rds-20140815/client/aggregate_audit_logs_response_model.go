// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAuditLogsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AggregateAuditLogsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AggregateAuditLogsResponse
	GetStatusCode() *int32
	SetBody(v *AggregateAuditLogsResponseBody) *AggregateAuditLogsResponse
	GetBody() *AggregateAuditLogsResponseBody
}

type AggregateAuditLogsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AggregateAuditLogsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AggregateAuditLogsResponse) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsResponse) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AggregateAuditLogsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AggregateAuditLogsResponse) GetBody() *AggregateAuditLogsResponseBody {
	return s.Body
}

func (s *AggregateAuditLogsResponse) SetHeaders(v map[string]*string) *AggregateAuditLogsResponse {
	s.Headers = v
	return s
}

func (s *AggregateAuditLogsResponse) SetStatusCode(v int32) *AggregateAuditLogsResponse {
	s.StatusCode = &v
	return s
}

func (s *AggregateAuditLogsResponse) SetBody(v *AggregateAuditLogsResponseBody) *AggregateAuditLogsResponse {
	s.Body = v
	return s
}

func (s *AggregateAuditLogsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
