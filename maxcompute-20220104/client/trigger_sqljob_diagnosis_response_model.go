// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerSQLJobDiagnosisResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TriggerSQLJobDiagnosisResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TriggerSQLJobDiagnosisResponse
	GetStatusCode() *int32
	SetBody(v *TriggerSQLJobDiagnosisResponseBody) *TriggerSQLJobDiagnosisResponse
	GetBody() *TriggerSQLJobDiagnosisResponseBody
}

type TriggerSQLJobDiagnosisResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TriggerSQLJobDiagnosisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TriggerSQLJobDiagnosisResponse) String() string {
	return dara.Prettify(s)
}

func (s TriggerSQLJobDiagnosisResponse) GoString() string {
	return s.String()
}

func (s *TriggerSQLJobDiagnosisResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TriggerSQLJobDiagnosisResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TriggerSQLJobDiagnosisResponse) GetBody() *TriggerSQLJobDiagnosisResponseBody {
	return s.Body
}

func (s *TriggerSQLJobDiagnosisResponse) SetHeaders(v map[string]*string) *TriggerSQLJobDiagnosisResponse {
	s.Headers = v
	return s
}

func (s *TriggerSQLJobDiagnosisResponse) SetStatusCode(v int32) *TriggerSQLJobDiagnosisResponse {
	s.StatusCode = &v
	return s
}

func (s *TriggerSQLJobDiagnosisResponse) SetBody(v *TriggerSQLJobDiagnosisResponseBody) *TriggerSQLJobDiagnosisResponse {
	s.Body = v
	return s
}

func (s *TriggerSQLJobDiagnosisResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
