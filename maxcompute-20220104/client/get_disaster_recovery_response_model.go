// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDisasterRecoveryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDisasterRecoveryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDisasterRecoveryResponse
	GetStatusCode() *int32
	SetBody(v *GetDisasterRecoveryResponseBody) *GetDisasterRecoveryResponse
	GetBody() *GetDisasterRecoveryResponseBody
}

type GetDisasterRecoveryResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDisasterRecoveryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDisasterRecoveryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryResponse) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDisasterRecoveryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDisasterRecoveryResponse) GetBody() *GetDisasterRecoveryResponseBody {
	return s.Body
}

func (s *GetDisasterRecoveryResponse) SetHeaders(v map[string]*string) *GetDisasterRecoveryResponse {
	s.Headers = v
	return s
}

func (s *GetDisasterRecoveryResponse) SetStatusCode(v int32) *GetDisasterRecoveryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDisasterRecoveryResponse) SetBody(v *GetDisasterRecoveryResponseBody) *GetDisasterRecoveryResponse {
	s.Body = v
	return s
}

func (s *GetDisasterRecoveryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
