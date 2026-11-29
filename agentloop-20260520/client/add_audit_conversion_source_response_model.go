// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddAuditConversionSourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddAuditConversionSourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddAuditConversionSourceResponse
	GetStatusCode() *int32
}

type AddAuditConversionSourceResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s AddAuditConversionSourceResponse) String() string {
	return dara.Prettify(s)
}

func (s AddAuditConversionSourceResponse) GoString() string {
	return s.String()
}

func (s *AddAuditConversionSourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddAuditConversionSourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddAuditConversionSourceResponse) SetHeaders(v map[string]*string) *AddAuditConversionSourceResponse {
	s.Headers = v
	return s
}

func (s *AddAuditConversionSourceResponse) SetStatusCode(v int32) *AddAuditConversionSourceResponse {
	s.StatusCode = &v
	return s
}

func (s *AddAuditConversionSourceResponse) Validate() error {
	return dara.Validate(s)
}
