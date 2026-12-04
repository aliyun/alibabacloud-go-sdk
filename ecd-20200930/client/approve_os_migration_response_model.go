// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveOsMigrationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ApproveOsMigrationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ApproveOsMigrationResponse
	GetStatusCode() *int32
	SetBody(v *ApproveOsMigrationResponseBody) *ApproveOsMigrationResponse
	GetBody() *ApproveOsMigrationResponseBody
}

type ApproveOsMigrationResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ApproveOsMigrationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ApproveOsMigrationResponse) String() string {
	return dara.Prettify(s)
}

func (s ApproveOsMigrationResponse) GoString() string {
	return s.String()
}

func (s *ApproveOsMigrationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ApproveOsMigrationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ApproveOsMigrationResponse) GetBody() *ApproveOsMigrationResponseBody {
	return s.Body
}

func (s *ApproveOsMigrationResponse) SetHeaders(v map[string]*string) *ApproveOsMigrationResponse {
	s.Headers = v
	return s
}

func (s *ApproveOsMigrationResponse) SetStatusCode(v int32) *ApproveOsMigrationResponse {
	s.StatusCode = &v
	return s
}

func (s *ApproveOsMigrationResponse) SetBody(v *ApproveOsMigrationResponseBody) *ApproveOsMigrationResponse {
	s.Body = v
	return s
}

func (s *ApproveOsMigrationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
