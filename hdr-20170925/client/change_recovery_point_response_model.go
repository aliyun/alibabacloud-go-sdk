// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeRecoveryPointResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ChangeRecoveryPointResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ChangeRecoveryPointResponse
	GetStatusCode() *int32
	SetBody(v *ChangeRecoveryPointResponseBody) *ChangeRecoveryPointResponse
	GetBody() *ChangeRecoveryPointResponseBody
}

type ChangeRecoveryPointResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ChangeRecoveryPointResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ChangeRecoveryPointResponse) String() string {
	return dara.Prettify(s)
}

func (s ChangeRecoveryPointResponse) GoString() string {
	return s.String()
}

func (s *ChangeRecoveryPointResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ChangeRecoveryPointResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ChangeRecoveryPointResponse) GetBody() *ChangeRecoveryPointResponseBody {
	return s.Body
}

func (s *ChangeRecoveryPointResponse) SetHeaders(v map[string]*string) *ChangeRecoveryPointResponse {
	s.Headers = v
	return s
}

func (s *ChangeRecoveryPointResponse) SetStatusCode(v int32) *ChangeRecoveryPointResponse {
	s.StatusCode = &v
	return s
}

func (s *ChangeRecoveryPointResponse) SetBody(v *ChangeRecoveryPointResponseBody) *ChangeRecoveryPointResponse {
	s.Body = v
	return s
}

func (s *ChangeRecoveryPointResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
