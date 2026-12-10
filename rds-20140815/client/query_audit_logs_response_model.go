// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAuditLogsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryAuditLogsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryAuditLogsResponse
	GetStatusCode() *int32
	SetBody(v *QueryAuditLogsResponseBody) *QueryAuditLogsResponse
	GetBody() *QueryAuditLogsResponseBody
}

type QueryAuditLogsResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryAuditLogsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryAuditLogsResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsResponse) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryAuditLogsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryAuditLogsResponse) GetBody() *QueryAuditLogsResponseBody {
	return s.Body
}

func (s *QueryAuditLogsResponse) SetHeaders(v map[string]*string) *QueryAuditLogsResponse {
	s.Headers = v
	return s
}

func (s *QueryAuditLogsResponse) SetStatusCode(v int32) *QueryAuditLogsResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryAuditLogsResponse) SetBody(v *QueryAuditLogsResponseBody) *QueryAuditLogsResponse {
	s.Body = v
	return s
}

func (s *QueryAuditLogsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
