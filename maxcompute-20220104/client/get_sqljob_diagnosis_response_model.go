// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSQLJobDiagnosisResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSQLJobDiagnosisResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSQLJobDiagnosisResponse
	GetStatusCode() *int32
	SetBody(v *GetSQLJobDiagnosisResponseBody) *GetSQLJobDiagnosisResponse
	GetBody() *GetSQLJobDiagnosisResponseBody
}

type GetSQLJobDiagnosisResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSQLJobDiagnosisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSQLJobDiagnosisResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSQLJobDiagnosisResponse) GoString() string {
	return s.String()
}

func (s *GetSQLJobDiagnosisResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSQLJobDiagnosisResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSQLJobDiagnosisResponse) GetBody() *GetSQLJobDiagnosisResponseBody {
	return s.Body
}

func (s *GetSQLJobDiagnosisResponse) SetHeaders(v map[string]*string) *GetSQLJobDiagnosisResponse {
	s.Headers = v
	return s
}

func (s *GetSQLJobDiagnosisResponse) SetStatusCode(v int32) *GetSQLJobDiagnosisResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSQLJobDiagnosisResponse) SetBody(v *GetSQLJobDiagnosisResponseBody) *GetSQLJobDiagnosisResponse {
	s.Body = v
	return s
}

func (s *GetSQLJobDiagnosisResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
