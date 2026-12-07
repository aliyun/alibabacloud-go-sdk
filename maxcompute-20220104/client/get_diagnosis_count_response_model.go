// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDiagnosisCountResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDiagnosisCountResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDiagnosisCountResponse
	GetStatusCode() *int32
	SetBody(v *GetDiagnosisCountResponseBody) *GetDiagnosisCountResponse
	GetBody() *GetDiagnosisCountResponseBody
}

type GetDiagnosisCountResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDiagnosisCountResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDiagnosisCountResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDiagnosisCountResponse) GoString() string {
	return s.String()
}

func (s *GetDiagnosisCountResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDiagnosisCountResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDiagnosisCountResponse) GetBody() *GetDiagnosisCountResponseBody {
	return s.Body
}

func (s *GetDiagnosisCountResponse) SetHeaders(v map[string]*string) *GetDiagnosisCountResponse {
	s.Headers = v
	return s
}

func (s *GetDiagnosisCountResponse) SetStatusCode(v int32) *GetDiagnosisCountResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDiagnosisCountResponse) SetBody(v *GetDiagnosisCountResponseBody) *GetDiagnosisCountResponse {
	s.Body = v
	return s
}

func (s *GetDiagnosisCountResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
