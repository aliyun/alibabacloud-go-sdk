// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAuditLogExportResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAuditLogExportResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAuditLogExportResponse
	GetStatusCode() *int32
	SetBody(v *CreateAuditLogExportResponseBody) *CreateAuditLogExportResponse
	GetBody() *CreateAuditLogExportResponseBody
}

type CreateAuditLogExportResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAuditLogExportResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAuditLogExportResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditLogExportResponse) GoString() string {
	return s.String()
}

func (s *CreateAuditLogExportResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAuditLogExportResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAuditLogExportResponse) GetBody() *CreateAuditLogExportResponseBody {
	return s.Body
}

func (s *CreateAuditLogExportResponse) SetHeaders(v map[string]*string) *CreateAuditLogExportResponse {
	s.Headers = v
	return s
}

func (s *CreateAuditLogExportResponse) SetStatusCode(v int32) *CreateAuditLogExportResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAuditLogExportResponse) SetBody(v *CreateAuditLogExportResponseBody) *CreateAuditLogExportResponse {
	s.Body = v
	return s
}

func (s *CreateAuditLogExportResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
