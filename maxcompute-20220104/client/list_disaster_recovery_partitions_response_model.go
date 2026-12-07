// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryPartitionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDisasterRecoveryPartitionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDisasterRecoveryPartitionsResponse
	GetStatusCode() *int32
	SetBody(v *ListDisasterRecoveryPartitionsResponseBody) *ListDisasterRecoveryPartitionsResponse
	GetBody() *ListDisasterRecoveryPartitionsResponseBody
}

type ListDisasterRecoveryPartitionsResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDisasterRecoveryPartitionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDisasterRecoveryPartitionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryPartitionsResponse) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryPartitionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDisasterRecoveryPartitionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDisasterRecoveryPartitionsResponse) GetBody() *ListDisasterRecoveryPartitionsResponseBody {
	return s.Body
}

func (s *ListDisasterRecoveryPartitionsResponse) SetHeaders(v map[string]*string) *ListDisasterRecoveryPartitionsResponse {
	s.Headers = v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponse) SetStatusCode(v int32) *ListDisasterRecoveryPartitionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponse) SetBody(v *ListDisasterRecoveryPartitionsResponseBody) *ListDisasterRecoveryPartitionsResponse {
	s.Body = v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
