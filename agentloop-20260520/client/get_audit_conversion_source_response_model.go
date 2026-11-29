// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAuditConversionSourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAuditConversionSourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAuditConversionSourceResponse
	GetStatusCode() *int32
	SetBody(v *GetAuditConversionSourceResponseBody) *GetAuditConversionSourceResponse
	GetBody() *GetAuditConversionSourceResponseBody
}

type GetAuditConversionSourceResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAuditConversionSourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAuditConversionSourceResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAuditConversionSourceResponse) GoString() string {
	return s.String()
}

func (s *GetAuditConversionSourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAuditConversionSourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAuditConversionSourceResponse) GetBody() *GetAuditConversionSourceResponseBody {
	return s.Body
}

func (s *GetAuditConversionSourceResponse) SetHeaders(v map[string]*string) *GetAuditConversionSourceResponse {
	s.Headers = v
	return s
}

func (s *GetAuditConversionSourceResponse) SetStatusCode(v int32) *GetAuditConversionSourceResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAuditConversionSourceResponse) SetBody(v *GetAuditConversionSourceResponseBody) *GetAuditConversionSourceResponse {
	s.Body = v
	return s
}

func (s *GetAuditConversionSourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
