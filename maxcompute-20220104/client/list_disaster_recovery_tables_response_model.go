// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryTablesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDisasterRecoveryTablesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDisasterRecoveryTablesResponse
	GetStatusCode() *int32
	SetBody(v *ListDisasterRecoveryTablesResponseBody) *ListDisasterRecoveryTablesResponse
	GetBody() *ListDisasterRecoveryTablesResponseBody
}

type ListDisasterRecoveryTablesResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDisasterRecoveryTablesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDisasterRecoveryTablesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryTablesResponse) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryTablesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDisasterRecoveryTablesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDisasterRecoveryTablesResponse) GetBody() *ListDisasterRecoveryTablesResponseBody {
	return s.Body
}

func (s *ListDisasterRecoveryTablesResponse) SetHeaders(v map[string]*string) *ListDisasterRecoveryTablesResponse {
	s.Headers = v
	return s
}

func (s *ListDisasterRecoveryTablesResponse) SetStatusCode(v int32) *ListDisasterRecoveryTablesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponse) SetBody(v *ListDisasterRecoveryTablesResponseBody) *ListDisasterRecoveryTablesResponse {
	s.Body = v
	return s
}

func (s *ListDisasterRecoveryTablesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
