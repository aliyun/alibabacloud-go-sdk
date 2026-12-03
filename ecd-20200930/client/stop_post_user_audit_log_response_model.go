// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopPostUserAuditLogResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StopPostUserAuditLogResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StopPostUserAuditLogResponse
	GetStatusCode() *int32
	SetBody(v *StopPostUserAuditLogResponseBody) *StopPostUserAuditLogResponse
	GetBody() *StopPostUserAuditLogResponseBody
}

type StopPostUserAuditLogResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StopPostUserAuditLogResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopPostUserAuditLogResponse) String() string {
	return dara.Prettify(s)
}

func (s StopPostUserAuditLogResponse) GoString() string {
	return s.String()
}

func (s *StopPostUserAuditLogResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StopPostUserAuditLogResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StopPostUserAuditLogResponse) GetBody() *StopPostUserAuditLogResponseBody {
	return s.Body
}

func (s *StopPostUserAuditLogResponse) SetHeaders(v map[string]*string) *StopPostUserAuditLogResponse {
	s.Headers = v
	return s
}

func (s *StopPostUserAuditLogResponse) SetStatusCode(v int32) *StopPostUserAuditLogResponse {
	s.StatusCode = &v
	return s
}

func (s *StopPostUserAuditLogResponse) SetBody(v *StopPostUserAuditLogResponseBody) *StopPostUserAuditLogResponse {
	s.Body = v
	return s
}

func (s *StopPostUserAuditLogResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
