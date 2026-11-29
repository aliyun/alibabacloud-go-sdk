// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveAuditConversionSourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveAuditConversionSourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveAuditConversionSourceResponse
	GetStatusCode() *int32
}

type RemoveAuditConversionSourceResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s RemoveAuditConversionSourceResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveAuditConversionSourceResponse) GoString() string {
	return s.String()
}

func (s *RemoveAuditConversionSourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveAuditConversionSourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveAuditConversionSourceResponse) SetHeaders(v map[string]*string) *RemoveAuditConversionSourceResponse {
	s.Headers = v
	return s
}

func (s *RemoveAuditConversionSourceResponse) SetStatusCode(v int32) *RemoveAuditConversionSourceResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveAuditConversionSourceResponse) Validate() error {
	return dara.Validate(s)
}
